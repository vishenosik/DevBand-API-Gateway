package s3

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestNewSkipsUnconfiguredBucket(t *testing.T) {
	t.Parallel()

	store, err := New(context.Background(), config.S3Config{}, "")
	require.NoError(t, err)
	require.Nil(t, store)

	store, err = New(context.Background(), config.S3Config{}, "   ")
	require.NoError(t, err)
	require.Nil(t, store)
}

func TestNewReturnsStoreWhenBucketEnsureWouldFail(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	store, err := New(ctx, config.S3Config{
		Endpoint:     "http://127.0.0.1:1",
		Region:       "us-east-1",
		AccessKey:    "test",
		SecretKey:    "test",
		UsePathStyle: true,
	}, "images")
	require.NoError(t, err)
	require.NotNil(t, store)
	cancel()
}

type stubObjectAPI struct {
	headErr   error
	createErr error
	putErr    error
	getErr    error
	getOut    *s3.GetObjectOutput

	heads   atomic.Int32
	creates atomic.Int32
	puts    atomic.Int32
}

func (s *stubObjectAPI) HeadBucket(context.Context, *s3.HeadBucketInput, ...func(*s3.Options)) (*s3.HeadBucketOutput, error) {
	s.heads.Add(1)
	if s.headErr != nil {
		return nil, s.headErr
	}
	return &s3.HeadBucketOutput{}, nil
}

func (s *stubObjectAPI) CreateBucket(context.Context, *s3.CreateBucketInput, ...func(*s3.Options)) (*s3.CreateBucketOutput, error) {
	s.creates.Add(1)
	if s.createErr != nil {
		return nil, s.createErr
	}
	return &s3.CreateBucketOutput{}, nil
}

func (s *stubObjectAPI) PutObject(context.Context, *s3.PutObjectInput, ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	s.puts.Add(1)
	if s.putErr != nil {
		return nil, s.putErr
	}
	return &s3.PutObjectOutput{}, nil
}

func (s *stubObjectAPI) GetObject(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.getOut != nil {
		return s.getOut, nil
	}
	return &s3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(nil))}, nil
}

func testClient(api objectAPI) *client {
	return &client{
		api:    api,
		bucket: "images",
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func TestPutEnsuresBucketUntilStoreIsReady(t *testing.T) {
	t.Parallel()

	api := &stubObjectAPI{headErr: errors.New("connection refused")}
	store := testClient(api)

	err := store.Put(context.Background(), repositories.PutObject{
		Key:         "a.png",
		ContentType: "image/png",
		Body:        bytes.NewReader([]byte("img")),
		Size:        3,
	})
	require.NoError(t, err)
	require.Equal(t, int32(1), api.heads.Load())
	require.Equal(t, int32(1), api.creates.Load())
	require.Equal(t, int32(1), api.puts.Load())
	require.True(t, store.ready.Load())

	require.NoError(t, store.Put(context.Background(), repositories.PutObject{
		Key:         "b.png",
		ContentType: "image/png",
		Body:        bytes.NewReader([]byte("img")),
		Size:        3,
	}))
	require.Equal(t, int32(1), api.heads.Load())
	require.Equal(t, int32(1), api.creates.Load())
	require.Equal(t, int32(2), api.puts.Load())
}

func TestPutFailsWhenBucketCannotBeEnsured(t *testing.T) {
	t.Parallel()

	api := &stubObjectAPI{
		headErr:   errors.New("connection refused"),
		createErr: errors.New("connection refused"),
	}
	store := testClient(api)

	err := store.Put(context.Background(), repositories.PutObject{
		Key:         "a.png",
		ContentType: "image/png",
		Body:        bytes.NewReader([]byte("img")),
		Size:        3,
	})
	require.ErrorContains(t, err, "put s3 object")
	require.ErrorContains(t, err, "ensure s3 bucket")
	require.Equal(t, int32(0), api.puts.Load())
	require.False(t, store.ready.Load())
}

func TestEnsureBucketAlreadyOwned(t *testing.T) {
	t.Parallel()

	api := &stubObjectAPI{
		headErr:   errors.New("missing"),
		createErr: &types.BucketAlreadyOwnedByYou{Message: awsString("owned")},
	}
	store := testClient(api)

	require.NoError(t, store.ensureBucket(context.Background()))
	require.True(t, store.ready.Load())
}

func TestGetNotFound(t *testing.T) {
	t.Parallel()

	api := &stubObjectAPI{getErr: &types.NoSuchKey{Message: awsString("gone")}}
	store := testClient(api)

	_, err := store.Get(context.Background(), "missing.png")
	require.ErrorIs(t, err, xerrors.ErrNotFound)
}

func TestGetSuccess(t *testing.T) {
	t.Parallel()

	contentType := "image/png"
	size := int64(4)
	api := &stubObjectAPI{getOut: &s3.GetObjectOutput{
		Body:          io.NopCloser(bytes.NewReader([]byte("data"))),
		ContentType:   &contentType,
		ContentLength: &size,
	}}
	store := testClient(api)

	got, err := store.Get(context.Background(), "a.png")
	require.NoError(t, err)
	require.Equal(t, "a.png", got.Key)
	require.Equal(t, "image/png", got.ContentType)
	require.Equal(t, int64(4), got.Size)
	body, err := io.ReadAll(got.Body)
	require.NoError(t, err)
	require.Equal(t, "data", string(body))
	require.NoError(t, got.Body.Close())
}

func awsString(v string) *string {
	return &v
}
