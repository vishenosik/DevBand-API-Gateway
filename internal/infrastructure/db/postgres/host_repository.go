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

type hostRepository struct {
	pool *Pool
}

func (p *Pool) HostRepository() repositories.HostRepository {
	return &hostRepository{pool: p}
}

func (r *hostRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *hostRepository) Create(ctx context.Context, host entities.ValidatedHost) (*entities.Host, error) {
	_, err := r.q(ctx).CreateHost(ctx, dto.ToDbCreateHostParams(host))
	if err != nil {
		return nil, fmt.Errorf("create host: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, host.Value.ID())
}

func (r *hostRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Host, error) {
	row, err := r.q(ctx).GetHostById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get host by id: %w", err)
	}
	return dto.FromDbHostById(row), nil
}

func (r *hostRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*entities.Host, error) {
	rows, err := r.q(ctx).GetHostsByServiceId(ctx, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list hosts by service: %w", err)
	}
	return dto.FromDbHostList(rows), nil
}

func (r *hostRepository) FindAll(ctx context.Context) ([]*entities.Host, error) {
	rows, err := r.q(ctx).GetAllHosts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list hosts: %w", err)
	}
	return dto.FromDbHostAllList(rows), nil
}

func (r *hostRepository) Update(ctx context.Context, host entities.ValidatedHost) (*entities.Host, error) {
	if err := r.q(ctx).UpdateHost(ctx, dto.ToDbUpdateHostParams(host)); err != nil {
		return nil, fmt.Errorf("update host: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, host.Value.ID())
}

func (r *hostRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteHost(ctx, id); err != nil {
		return fmt.Errorf("delete host: %w", err)
	}
	return nil
}

var _ repositories.HostRepository = (*hostRepository)(nil)
