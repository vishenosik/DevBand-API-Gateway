package s3

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type bucketAPI interface {
	ListBuckets(ctx context.Context, params *s3.ListBucketsInput, optFns ...func(*s3.Options)) (*s3.ListBucketsOutput, error)
}

type pinger struct {
	api bucketAPI
	err error
}

func NewPinger(ctx context.Context, cfg config.S3Config) repositories.Pinger {
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return nil
	}

	api, err := newAPI(ctx, cfg)
	if err != nil {
		return &pinger{err: err}
	}
	return &pinger{api: api}
}

func (p *pinger) Name() string {
	return "minio"
}

func (p *pinger) Ping(ctx context.Context) error {
	if p.err != nil {
		return fmt.Errorf("minio ping: %w", p.err)
	}
	if _, err := p.api.ListBuckets(ctx, &s3.ListBucketsInput{}); err != nil {
		return fmt.Errorf("minio ping: %w", err)
	}
	return nil
}

var _ repositories.Pinger = (*pinger)(nil)
