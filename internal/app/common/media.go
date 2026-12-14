package common

import (
	"io"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
)

type MediaResult struct {
	Kind        command.MediaKind
	Key         string
	URL         string
	Filename    string
	ContentType string
	Size        int64
}

type MediaObject struct {
	Kind        command.MediaKind
	Key         string
	Filename    string
	ContentType string
	Size        int64
	Body        io.ReadCloser
}
