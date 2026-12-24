package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/postgres/dto"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type checkResultRepository struct {
	pool *Pool
}

func (p *Pool) CheckResultRepository() repositories.CheckResultRepository {
	return &checkResultRepository{pool: p}
}

func (r *checkResultRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *checkResultRepository) CreateBatch(ctx context.Context, results []*entities.CheckResult) error {
	for _, result := range results {
		if _, err := r.q(ctx).CreateCheckResult(ctx, dto.ToDbCreateCheckResultParams(result)); err != nil {
			return fmt.Errorf("create check result: %w", dto.PgError(err))
		}
	}
	return nil
}

func (r *checkResultRepository) FindLatestByServiceID(ctx context.Context, serviceID uuid.UUID, limit int32) ([]*entities.CheckResult, error) {
	rows, err := r.q(ctx).GetLatestCheckResultsByServiceId(ctx, dto.ToDbGetLatestCheckResultsByServiceIdParams(serviceID, limit))
	if err != nil {
		return nil, fmt.Errorf("list latest check results: %w", err)
	}
	return dto.FromDbCheckResultList(rows), nil
}

func (r *checkResultRepository) FindAvailabilityBuckets(ctx context.Context, serviceIDs []uuid.UUID, from, to time.Time, bucketSec int32) ([]repositories.AvailabilityBucketRow, error) {
	if len(serviceIDs) == 0 {
		return []repositories.AvailabilityBucketRow{}, nil
	}
	rows, err := r.q(ctx).GetAvailabilityBuckets(ctx, dto.ToDbGetAvailabilityBucketsParams(serviceIDs, from, to, bucketSec))
	if err != nil {
		return nil, fmt.Errorf("find availability buckets: %w", err)
	}
	return dto.FromDbAvailabilityBucketList(rows), nil
}

func (r *checkResultRepository) DeleteStale(ctx context.Context, olderThan time.Time) (int64, error) {
	n, err := r.q(ctx).DeleteStaleCheckResults(ctx, dto.ToDbDeleteStaleCheckResultsParams(olderThan))
	if err != nil {
		return 0, fmt.Errorf("delete stale check results: %w", err)
	}
	return n, nil
}

var _ repositories.CheckResultRepository = (*checkResultRepository)(nil)
