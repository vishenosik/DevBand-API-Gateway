package query

import "github.com/vishenosik/devband-api-gateway/internal/app/command"

type GetMediaQuery struct {
	Kind command.MediaKind
	Key  string
}
