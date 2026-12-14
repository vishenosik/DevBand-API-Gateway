package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
)

type GroupUseCase interface {
	Create(ctx context.Context, cmd *command.CreateGroupCommand) (*common.GroupResult, error)
	Update(ctx context.Context, cmd *command.UpdateGroupCommand) (*common.GroupResult, error)
	Delete(ctx context.Context, cmd *command.DeleteGroupCommand) (*common.DeleteResult, error)
	GetByID(ctx context.Context, q *query.GetGroupByIDQuery) (*common.GroupResult, error)
	List(ctx context.Context) ([]*common.GroupResult, error)
}
