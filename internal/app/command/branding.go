package command

import "github.com/vishenosik/devband-api-gateway/internal/domain/entities"

type UpdateBrandingNameCommand struct {
	ServiceName string
}

type SetBrandingAssetCommand struct {
	Kind        entities.BrandingAssetKind
	Filename    string
	ContentType string
	Size        int64
	Body        []byte
}
