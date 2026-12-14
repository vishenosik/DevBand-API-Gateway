package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
)

type WikiUseCase interface {
	Tree(ctx context.Context) (*common.WikiTreeResult, error)
	GetDocument(ctx context.Context, q *query.GetWikiDocumentByIDQuery) (*common.WikiDocumentResult, error)

	CreateSection(ctx context.Context, cmd *command.CreateWikiSectionCommand) (*common.WikiSectionResult, error)
	UpdateSection(ctx context.Context, cmd *command.UpdateWikiSectionCommand) (*common.WikiSectionResult, error)
	DeleteSection(ctx context.Context, cmd *command.DeleteWikiSectionCommand) (*common.DeleteResult, error)

	CreateDocument(ctx context.Context, cmd *command.CreateWikiDocumentCommand) (*common.WikiDocumentResult, error)
	UpdateDocument(ctx context.Context, cmd *command.UpdateWikiDocumentCommand) (*common.WikiDocumentResult, error)
	DeleteDocument(ctx context.Context, cmd *command.DeleteWikiDocumentCommand) (*common.DeleteResult, error)
}
