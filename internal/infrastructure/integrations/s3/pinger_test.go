package s3

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

type stubBucketAPI struct {
	err error
}

func (s stubBucketAPI) ListBuckets(context.Context, *s3.ListBucketsInput, ...func(*s3.Options)) (*s3.ListBucketsOutput, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &s3.ListBucketsOutput{}, nil
}

func TestNewPinger(t *testing.T) {
	t.Parallel()

	require.Nil(t, NewPinger(context.Background(), config.S3Config{}))
	require.Nil(t, NewPinger(context.Background(), config.S3Config{Endpoint: "   "}))
}

func TestPingerName(t *testing.T) {
	t.Parallel()

	require.Equal(t, "minio", (&pinger{}).Name())
}

func TestPingerPing(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		p := &pinger{api: stubBucketAPI{}}
		require.NoError(t, p.Ping(context.Background()))
	})

	t.Run("list buckets error", func(t *testing.T) {
		t.Parallel()

		p := &pinger{api: stubBucketAPI{err: errors.New("connection refused")}}
		require.ErrorContains(t, p.Ping(context.Background()), "minio ping")
	})

	t.Run("constructor error", func(t *testing.T) {
		t.Parallel()

		p := &pinger{err: errors.New("load aws config")}
		require.ErrorContains(t, p.Ping(context.Background()), "load aws config")
	})
}
