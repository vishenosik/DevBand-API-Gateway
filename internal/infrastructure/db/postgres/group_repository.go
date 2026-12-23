package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/postgres/dto"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type groupRepository struct {
	pool *Pool
}

func (p *Pool) GroupRepository() repositories.GroupRepository {
	return &groupRepository{pool: p}
}

func (r *groupRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *groupRepository) Create(ctx context.Context, group entities.ValidatedGroup) (*entities.Group, error) {
	_, err := r.q(ctx).CreateGroup(ctx, dto.ToDbCreateGroupParams(group))
	if err != nil {
		return nil, fmt.Errorf("create group: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, group.Value.ID())
}

func (r *groupRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Group, error) {
	row, err := r.q(ctx).GetGroupById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get group by id: %w", err)
	}
	return dto.FromDbGroup(row), nil
}

func (r *groupRepository) FindByName(ctx context.Context, name string) (*entities.Group, error) {
	row, err := r.q(ctx).GetGroupByName(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get group by name: %w", err)
	}
	return dto.FromDbGroup(row), nil
}

func (r *groupRepository) FindAll(ctx context.Context) ([]*entities.Group, error) {
	rows, err := r.q(ctx).GetAllGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("list groups: %w", err)
	}
	return dto.FromDbGroupList(rows), nil
}

func (r *groupRepository) Update(ctx context.Context, group entities.ValidatedGroup) (*entities.Group, error) {
	if err := r.q(ctx).UpdateGroup(ctx, dto.ToDbUpdateGroupParams(group)); err != nil {
		return nil, fmt.Errorf("update group: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, group.Value.ID())
}

func (r *groupRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteGroup(ctx, id); err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	return nil
}

var _ repositories.GroupRepository = (*groupRepository)(nil)
