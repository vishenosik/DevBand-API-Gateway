package s3

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/sethvargo/go-retry"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

const (
	ensureBucketRetryInterval = time.Second
	ensureBucketMaxRetries    = 10
)

type objectAPI interface {
	HeadBucket(ctx context.Context, params *s3.HeadBucketInput, optFns ...func(*s3.Options)) (*s3.HeadBucketOutput, error)
	CreateBucket(ctx context.Context, params *s3.CreateBucketInput, optFns ...func(*s3.Options)) (*s3.CreateBucketOutput, error)
	PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error)
}

type client struct {
	api    objectAPI
	bucket string
	logger *slog.Logger
	ready  atomic.Bool
}

func New(ctx context.Context, cfg config.S3Config, bucket string) (repositories.ObjectStore, error) {
	bucket = strings.TrimSpace(bucket)
	if bucket == "" {
		return nil, nil //nolint:nilnil
	}

	api, err := newAPI(ctx, cfg)
	if err != nil {
		return nil, err
	}

	store := &client{
		api:    api,
		bucket: bucket,
		logger: slog.Default().With(
			slog.String("component", "s3-store"),
			slog.String("bucket", bucket),
		),
	}

	go func() {
		if err := store.ensureBucketRetry(ctx); err != nil {
			store.logger.Error("ensure s3 bucket failed after retries", logs.Error(err))
			return
		}
		store.logger.Info("s3 bucket ready")
	}()

	return store, nil
}

func newAPI(ctx context.Context, cfg config.S3Config) (*s3.Client, error) {
	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.Region),
	}
	if cfg.AccessKey != "" || cfg.SecretKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	return s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
		if endpoint := strings.TrimSpace(cfg.Endpoint); endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	}), nil
}

func (c *client) ensureBucketRetry(ctx context.Context) error {
	backoff := retry.NewFibonacci(ensureBucketRetryInterval)
	backoff = retry.WithMaxRetries(ensureBucketMaxRetries, backoff)

	return retry.Do(ctx, backoff, func(ctx context.Context) error {
		if err := c.ensureBucket(ctx); err != nil {
			c.logger.Debug("ensure s3 bucket error", logs.Error(err))
			return retry.RetryableError(err)
		}
		return nil
	})
}

func (c *client) readyBucket(ctx context.Context) error {
	if c.ready.Load() {
		return nil
	}
	return c.ensureBucket(ctx)
}

func (c *client) ensureBucket(ctx context.Context) error {
	_, err := c.api.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(c.bucket)})
	if err == nil {
		c.ready.Store(true)
		return nil
	}
	_, err = c.api.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(c.bucket)})
	if err == nil {
		c.ready.Store(true)
		return nil
	}
	var already *types.BucketAlreadyOwnedByYou
	var exists *types.BucketAlreadyExists
	if errors.As(err, &already) || errors.As(err, &exists) {
		c.ready.Store(true)
		return nil
	}
	return fmt.Errorf("ensure s3 bucket %s: %w", c.bucket, err)
}

func (c *client) Put(ctx context.Context, object repositories.PutObject) error {
	if err := c.readyBucket(ctx); err != nil {
		return fmt.Errorf("put s3 object: %w", err)
	}

	input := &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(object.Key),
		Body:        object.Body,
		ContentType: aws.String(object.ContentType),
	}
	if object.Size > 0 {
		input.ContentLength = aws.Int64(object.Size)
	}
	if _, err := c.api.PutObject(ctx, input); err != nil {
		return fmt.Errorf("put s3 object: %w", err)
	}
	return nil
}

func (c *client) Get(ctx context.Context, key string) (*repositories.StoredObject, error) {
	out, err := c.api.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get s3 object: %w", err)
	}

	contentType := "application/octet-stream"
	if out.ContentType != nil && *out.ContentType != "" {
		contentType = *out.ContentType
	}
	var size int64
	if out.ContentLength != nil {
		size = *out.ContentLength
	}

	return &repositories.StoredObject{
		Key:         key,
		ContentType: contentType,
		Size:        size,
		Body:        out.Body,
	}, nil
}

func isNotFound(err error) bool {
	var nsk *types.NoSuchKey
	if errors.As(err, &nsk) {
		return true
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound", "NoSuchBucket":
			return true
		}
	}
	return false
}

var (
	_ repositories.ObjectStore = (*client)(nil)
	_ objectAPI                = (*s3.Client)(nil)
)
