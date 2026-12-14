package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type groupRepository struct {
	queries *db.Queries
}

func NewGroupRepository(queries *db.Queries) repositories.GroupRepository {
	return &groupRepository{queries: queries}
}

func (r *groupRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *groupRepository) Create(ctx context.Context, group entities.ValidatedGroup) (*entities.Group, error) {
	g := group.Value
	_, err := r.q(ctx).CreateGroup(ctx, db.CreateGroupParams{
		ID:          g.ID(),
		Name:        g.Name(),
		Description: textFromString(g.Description()),
		CreatedAt:   timestamptzFromTime(g.CreatedAt()),
		UpdatedAt:   timestamptzFromTime(g.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, g.ID())
}

func (r *groupRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Group, error) {
	row, err := r.q(ctx).GetGroupById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBGroup(row), nil
}

func (r *groupRepository) FindByName(ctx context.Context, name string) (*entities.Group, error) {
	row, err := r.q(ctx).GetGroupByName(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBGroup(row), nil
}

func (r *groupRepository) FindAll(ctx context.Context) ([]*entities.Group, error) {
	rows, err := r.q(ctx).GetAllGroups(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.Group, len(rows))
	for i, row := range rows {
		out[i] = fromDBGroup(row)
	}
	return out, nil
}

func (r *groupRepository) Update(ctx context.Context, group entities.ValidatedGroup) (*entities.Group, error) {
	g := group.Value
	err := r.q(ctx).UpdateGroup(ctx, db.UpdateGroupParams{
		ID:          g.ID(),
		Name:        g.Name(),
		Description: textFromString(g.Description()),
		UpdatedAt:   timestamptzFromTime(g.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, g.ID())
}

func (r *groupRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteGroup(ctx, id)
}

func fromDBGroup(row db.ServiceGroup) *entities.Group {
	return entities.NewGroup(
		entities.GroupVariants{
			Name:        row.Name,
			Description: stringFromText(row.Description),
		},
		entities.CreatedGroup(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

var _ repositories.GroupRepository = (*groupRepository)(nil)
