package command

import "io"

type MediaKind string

const (
	MediaKindImages MediaKind = "images"
	MediaKindFiles  MediaKind = "files"
)

type UploadMediaCommand struct {
	Kind        MediaKind
	Filename    string
	ContentType string
	Size        int64
	Body        io.Reader
}
