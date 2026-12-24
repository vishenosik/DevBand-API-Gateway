package rest

import (
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"

	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

const brandingUploadLimit = entities.MaxBrandingAssetBytes

type BrandingHandler struct {
	uc interfaces.BrandingUseCase
}

func NewBrandingHandler(uc interfaces.BrandingUseCase) *BrandingHandler {
	return &BrandingHandler{uc: uc}
}

func (h *BrandingHandler) Get() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		result, err := h.uc.Get(r.Context())
		if err != nil {
			return err
		}
		render.JSON(w, r, brandingResponse(result))
		return nil
	})
}

func (h *BrandingHandler) GetLogo() http.Handler {
	return h.getAsset(entities.BrandingAssetLogo)
}

func (h *BrandingHandler) GetLogoDark() http.Handler {
	return h.getAsset(entities.BrandingAssetLogoDark)
}

func (h *BrandingHandler) GetFavicon() http.Handler {
	return h.getAsset(entities.BrandingAssetLogo)
}

func (h *BrandingHandler) getAsset(kind entities.BrandingAssetKind) http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		object, err := h.uc.GetAsset(r.Context(), kind)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", object.ContentType)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{
			"filename": string(kind),
		}))
		w.Header().Set("Content-Length", strconv.Itoa(len(object.Data)))
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		if !object.UpdatedAt.IsZero() {
			w.Header().Set("ETag", strconv.Quote(strconv.FormatInt(object.UpdatedAt.Unix(), 10)))
		}
		w.WriteHeader(http.StatusOK)
		_, err = w.Write(object.Data)
		return err
	})
}

func (h *BrandingHandler) Update() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		var req dto.UpdateBrandingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err)
		}
		result, err := h.uc.UpdateName(r.Context(), &command.UpdateBrandingNameCommand{
			ServiceName: req.ServiceName,
		})
		if err != nil {
			return err
		}
		render.JSON(w, r, brandingResponse(result))
		return nil
	})
}

func (h *BrandingHandler) UploadLogo() http.Handler {
	return h.uploadAsset(entities.BrandingAssetLogo)
}

func (h *BrandingHandler) UploadLogoDark() http.Handler {
	return h.uploadAsset(entities.BrandingAssetLogoDark)
}

func (h *BrandingHandler) uploadAsset(kind entities.BrandingAssetKind) http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		r.Body = http.MaxBytesReader(w, r.Body, brandingUploadLimit+1<<20)
		if err := r.ParseMultipartForm(brandingUploadLimit); err != nil {
			return fmt.Errorf("%w: %w", dto.ErrInvalidRequestBody, err)
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			return xerrors.BrandingAssetRequiredError()
		}
		defer file.Close()

		payload, err := io.ReadAll(io.LimitReader(file, brandingUploadLimit+1))
		if err != nil {
			return fmt.Errorf("read branding asset: %w", err)
		}
		if int64(len(payload)) > brandingUploadLimit {
			return xerrors.BrandingAssetTooLargeError()
		}

		result, err := h.uc.SetAsset(r.Context(), &command.SetBrandingAssetCommand{
			Kind:        kind,
			Filename:    path.Base(header.Filename),
			ContentType: header.Header.Get("Content-Type"),
			Size:        int64(len(payload)),
			Body:        payload,
		})
		if err != nil {
			return err
		}
		render.JSON(w, r, brandingResponse(result))
		return nil
	})
}

func (h *BrandingHandler) ClearLogo() http.Handler {
	return h.clearAsset(entities.BrandingAssetLogo)
}

func (h *BrandingHandler) ClearLogoDark() http.Handler {
	return h.clearAsset(entities.BrandingAssetLogoDark)
}

func (h *BrandingHandler) clearAsset(kind entities.BrandingAssetKind) http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		result, err := h.uc.ClearAsset(r.Context(), kind)
		if err != nil {
			return err
		}
		render.JSON(w, r, brandingResponse(result))
		return nil
	})
}

func brandingResponse(result *common.BrandingResult) dto.BrandingResponse {
	if result == nil {
		result = common.BrandingFromEntity(nil)
	}
	return dto.BrandingResponse{
		ServiceName: result.ServiceName,
		LogoURL:     result.LogoURL,
		LogoDarkURL: result.LogoDarkURL,
		UpdatedAt:   result.UpdatedAt,
	}
}
