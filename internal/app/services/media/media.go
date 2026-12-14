package media

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/url"
	"path"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const (
	maxMediaBytes = 8 << 20
	mediaURLBase  = "/api/media/"
)

type useCase struct {
	images repositories.ObjectStore
	files  repositories.ObjectStore
}

func New(images, files repositories.ObjectStore) interfaces.MediaUseCase {
	return &useCase{images: images, files: files}
}

func (uc *useCase) Upload(ctx context.Context, cmd *command.UploadMediaCommand) (*common.MediaResult, error) {
	if cmd == nil || cmd.Body == nil {
		return nil, xerrors.MediaRequiredError()
	}
	store, err := uc.store(cmd.Kind)
	if err != nil {
		return nil, err
	}
	if cmd.Size > maxMediaBytes {
		return nil, xerrors.MediaTooLargeError()
	}

	payload, err := io.ReadAll(io.LimitReader(cmd.Body, maxMediaBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read media: %w", err)
	}
	size := int64(len(payload))
	if size == 0 {
		return nil, xerrors.MediaRequiredError()
	}
	if size > maxMediaBytes {
		return nil, xerrors.MediaTooLargeError()
	}

	filename := sanitizeFilename(cmd.Filename)
	if filename == "" {
		return nil, xerrors.MediaFilenameInvalidError()
	}

	contentType := strings.TrimSpace(cmd.ContentType)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	if mediaType, _, parseErr := mime.ParseMediaType(contentType); parseErr == nil {
		contentType = mediaType
	}
	if cmd.Kind == command.MediaKindImages && !strings.HasPrefix(contentType, "image/") {
		return nil, xerrors.MediaKindInvalidError()
	}

	key := uuid.Must(uuid.NewV7()).String() + "/" + filename
	if err := store.Put(ctx, repositories.PutObject{
		Key:         key,
		ContentType: contentType,
		Body:        bytes.NewReader(payload),
		Size:        size,
	}); err != nil {
		return nil, fmt.Errorf("store media: %w", err)
	}

	return &common.MediaResult{
		Kind:        cmd.Kind,
		Key:         key,
		URL:         publicURL(cmd.Kind, key),
		Filename:    filename,
		ContentType: contentType,
		Size:        size,
	}, nil
}

func (uc *useCase) Get(ctx context.Context, q *query.GetMediaQuery) (*common.MediaObject, error) {
	if q == nil {
		return nil, xerrors.MediaKeyInvalidError()
	}
	store, err := uc.store(q.Kind)
	if err != nil {
		return nil, err
	}
	key, err := normalizeKey(q.Key)
	if err != nil {
		return nil, err
	}
	object, err := store.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return &common.MediaObject{
		Kind:        q.Kind,
		Key:         object.Key,
		Filename:    path.Base(object.Key),
		ContentType: object.ContentType,
		Size:        object.Size,
		Body:        object.Body,
	}, nil
}

func (uc *useCase) store(kind command.MediaKind) (repositories.ObjectStore, error) {
	switch kind {
	case command.MediaKindImages:
		if uc.images == nil {
			return nil, xerrors.MediaStorageNotConfiguredError()
		}
		return uc.images, nil
	case command.MediaKindFiles:
		if uc.files == nil {
			return nil, xerrors.MediaStorageNotConfiguredError()
		}
		return uc.files, nil
	default:
		return nil, xerrors.MediaKindInvalidError()
	}
}

func sanitizeFilename(raw string) string {
	name := path.Base(strings.ReplaceAll(raw, "\\", "/"))
	name = strings.TrimSpace(name)
	if name == "." || name == ".." {
		return ""
	}

	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '.' || r == '-' || r == '_' || r == ' ':
			b.WriteRune(r)
		}
	}
	cleaned := strings.TrimSpace(strings.ReplaceAll(b.String(), "  ", " "))
	if cleaned == "" || strings.Trim(cleaned, ".") == "" {
		return ""
	}
	if len(cleaned) > 200 {
		cleaned = cleaned[:200]
	}
	return cleaned
}

func normalizeKey(raw string) (string, error) {
	key := strings.TrimPrefix(strings.TrimSpace(raw), "/")
	if key == "" {
		return "", xerrors.MediaKeyInvalidError()
	}
	cleaned := path.Clean(key)
	if cleaned == "." || strings.HasPrefix(cleaned, "..") || strings.Contains(cleaned, "../") {
		return "", xerrors.MediaKeyInvalidError()
	}
	return cleaned, nil
}

func publicURL(kind command.MediaKind, key string) string {
	parts := strings.Split(key, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return mediaURLBase + string(kind) + "/" + strings.Join(parts, "/")
}

var _ interfaces.MediaUseCase = (*useCase)(nil)
