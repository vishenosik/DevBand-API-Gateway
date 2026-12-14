package repositories

import (
	"context"
	"io"
)

type PutObject struct {
	Key         string
	ContentType string
	Body        io.Reader
	Size        int64
}

type StoredObject struct {
	Key         string
	ContentType string
	Size        int64
	Body        io.ReadCloser
}

type ObjectStore interface {
	Put(ctx context.Context, object PutObject) error
	Get(ctx context.Context, key string) (*StoredObject, error)
}
