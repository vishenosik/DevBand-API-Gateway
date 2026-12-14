package media

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type stubObjectStore struct {
	put func(context.Context, repositories.PutObject) error
	get func(context.Context, string) (*repositories.StoredObject, error)
}

func (s stubObjectStore) Put(ctx context.Context, object repositories.PutObject) error {
	if s.put != nil {
		return s.put(ctx, object)
	}
	return nil
}

func (s stubObjectStore) Get(ctx context.Context, key string) (*repositories.StoredObject, error) {
	if s.get != nil {
		return s.get(ctx, key)
	}
	return nil, xerrors.ErrNotFound
}

func TestUpload_ImagesAndFilesUseSeparateStores(t *testing.T) {
	t.Parallel()

	var imageKey, fileKey string
	images := stubObjectStore{put: func(_ context.Context, object repositories.PutObject) error {
		imageKey = object.Key
		require.Equal(t, "image/png", object.ContentType)
		return nil
	}}
	files := stubObjectStore{put: func(_ context.Context, object repositories.PutObject) error {
		fileKey = object.Key
		require.Equal(t, "application/pdf", object.ContentType)
		return nil
	}}

	uc := New(images, files)

	image, err := uc.Upload(context.Background(), &command.UploadMediaCommand{
		Kind:        command.MediaKindImages,
		Filename:    "photo.png",
		ContentType: "image/png",
		Size:        4,
		Body:        bytes.NewReader([]byte("data")),
	})
	require.NoError(t, err)
	require.Equal(t, command.MediaKindImages, image.Kind)
	require.True(t, strings.HasPrefix(image.URL, "/api/media/images/"))
	require.Equal(t, image.URL, "/api/media/images/"+image.Key)
	require.Equal(t, imageKey, image.Key)

	file, err := uc.Upload(context.Background(), &command.UploadMediaCommand{
		Kind:        command.MediaKindFiles,
		Filename:    "notes.pdf",
		ContentType: "application/pdf",
		Size:        4,
		Body:        bytes.NewReader([]byte("data")),
	})
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(file.URL, "/api/media/files/"))
	require.NotEqual(t, imageKey, fileKey)
}

func TestUpload_RejectsNonImageInImagesBucket(t *testing.T) {
	t.Parallel()

	_, err := New(stubObjectStore{}, stubObjectStore{}).Upload(context.Background(), &command.UploadMediaCommand{
		Kind:        command.MediaKindImages,
		Filename:    "notes.pdf",
		ContentType: "application/pdf",
		Size:        4,
		Body:        bytes.NewReader([]byte("data")),
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
}

func TestGet_UsesKindStore(t *testing.T) {
	t.Parallel()

	files := stubObjectStore{get: func(_ context.Context, key string) (*repositories.StoredObject, error) {
		require.Equal(t, "abc/notes.pdf", key)
		return &repositories.StoredObject{
			Key:         key,
			ContentType: "application/pdf",
			Size:        4,
			Body:        io.NopCloser(bytes.NewReader([]byte("data"))),
		}, nil
	}}

	got, err := New(nil, files).Get(context.Background(), &query.GetMediaQuery{
		Kind: command.MediaKindFiles,
		Key:  "abc/notes.pdf",
	})
	require.NoError(t, err)
	require.Equal(t, "notes.pdf", got.Filename)
	defer got.Body.Close()
}

func TestNormalizeKey(t *testing.T) {
	t.Parallel()

	key, err := normalizeKey("/abc/file.png")
	require.NoError(t, err)
	require.Equal(t, "abc/file.png", key)

	_, err = normalizeKey("../secret")
	require.ErrorIs(t, err, xerrors.ErrValidation)
}
