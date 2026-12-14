package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type WikiSectionRepository interface {
	Create(ctx context.Context, section entities.ValidatedWikiSection) (*entities.WikiSection, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.WikiSection, error)
	FindAll(ctx context.Context) ([]*entities.WikiSection, error)
	Update(ctx context.Context, section entities.ValidatedWikiSection) (*entities.WikiSection, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByIDs(ctx context.Context, ids []uuid.UUID) error
	MaxSortOrderByParent(ctx context.Context, parentID *uuid.UUID) (int32, error)
}

type WikiDocumentRepository interface {
	Create(ctx context.Context, document entities.ValidatedWikiDocument) (*entities.WikiDocument, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.WikiDocument, error)
	FindAllSummaries(ctx context.Context) ([]*entities.WikiDocument, error)
	Update(ctx context.Context, document entities.ValidatedWikiDocument) (*entities.WikiDocument, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteBySectionIDs(ctx context.Context, sectionIDs []uuid.UUID) error
}
