package rest

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

const mediaUploadLimit = 8 << 20

type MediaHandler struct {
	uc interfaces.MediaUseCase
}

func NewMediaHandler(uc interfaces.MediaUseCase) *MediaHandler {
	return &MediaHandler{uc: uc}
}

func (h *MediaHandler) Upload() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		kind, err := parseMediaKind(chi.URLParam(r, "kind"))
		if err != nil {
			return err
		}

		r.Body = http.MaxBytesReader(w, r.Body, mediaUploadLimit+1<<20)
		if err := r.ParseMultipartForm(mediaUploadLimit); err != nil {
			return fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err)
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			return xerrors.MediaRequiredError()
		}
		defer file.Close()

		result, err := h.uc.Upload(r.Context(), &command.UploadMediaCommand{
			Kind:        kind,
			Filename:    header.Filename,
			ContentType: header.Header.Get("Content-Type"),
			Size:        header.Size,
			Body:        file,
		})
		if err != nil {
			return err
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, dto.MediaResponse{
			Kind:        string(result.Kind),
			Key:         result.Key,
			URL:         result.URL,
			Filename:    result.Filename,
			ContentType: result.ContentType,
			Size:        result.Size,
		})
		return nil
	})
}

func (h *MediaHandler) Get() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		kind, err := parseMediaKind(chi.URLParam(r, "kind"))
		if err != nil {
			return err
		}
		object, err := h.uc.Get(r.Context(), &query.GetMediaQuery{
			Kind: kind,
			Key:  strings.TrimSpace(chi.URLParam(r, "*")),
		})
		if err != nil {
			return err
		}
		defer object.Body.Close()

		disposition := "inline"
		if !strings.HasPrefix(object.ContentType, "image/") {
			disposition = "attachment"
		}
		w.Header().Set("Content-Type", object.ContentType)
		w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{
			"filename": path.Base(object.Filename),
		}))
		if object.Size > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(object.Size, 10))
		}
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		w.WriteHeader(http.StatusOK)
		if _, err := io.Copy(w, object.Body); err != nil {
			return err
		}
		return nil
	})
}

func parseMediaKind(raw string) (command.MediaKind, error) {
	switch command.MediaKind(strings.TrimSpace(raw)) {
	case command.MediaKindImages:
		return command.MediaKindImages, nil
	case command.MediaKindFiles:
		return command.MediaKindFiles, nil
	default:
		return "", xerrors.MediaKindInvalidError()
	}
}
