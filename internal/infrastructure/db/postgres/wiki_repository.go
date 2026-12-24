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

type wikiSectionRepository struct {
	pool *Pool
}

func (p *Pool) WikiSectionRepository() repositories.WikiSectionRepository {
	return &wikiSectionRepository{pool: p}
}

func (r *wikiSectionRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *wikiSectionRepository) Create(ctx context.Context, section entities.ValidatedWikiSection) (*entities.WikiSection, error) {
	_, err := r.q(ctx).CreateWikiSection(ctx, dto.ToDbCreateWikiSectionParams(section))
	if err != nil {
		return nil, fmt.Errorf("create wiki section: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, section.Value.ID())
}

func (r *wikiSectionRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.WikiSection, error) {
	row, err := r.q(ctx).GetWikiSectionById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get wiki section by id: %w", err)
	}
	return dto.FromDbWikiSection(row), nil
}

func (r *wikiSectionRepository) FindAll(ctx context.Context) ([]*entities.WikiSection, error) {
	rows, err := r.q(ctx).ListAllSections(ctx)
	if err != nil {
		return nil, fmt.Errorf("list wiki sections: %w", err)
	}
	return dto.FromDbWikiSectionList(rows), nil
}

func (r *wikiSectionRepository) Update(ctx context.Context, section entities.ValidatedWikiSection) (*entities.WikiSection, error) {
	if err := r.q(ctx).UpdateWikiSection(ctx, dto.ToDbUpdateWikiSectionParams(section)); err != nil {
		return nil, fmt.Errorf("update wiki section: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, section.Value.ID())
}

func (r *wikiSectionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteWikiSection(ctx, id); err != nil {
		return fmt.Errorf("delete wiki section: %w", err)
	}
	return nil
}

func (r *wikiSectionRepository) DeleteByIDs(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	if err := r.q(ctx).DeleteWikiSectionsByIDs(ctx, ids); err != nil {
		return fmt.Errorf("delete wiki sections: %w", err)
	}
	return nil
}

func (r *wikiSectionRepository) MaxSortOrderByParent(ctx context.Context, parentID *uuid.UUID) (int32, error) {
	n, err := r.q(ctx).MaxSortOrderByParent(ctx, dto.ToDbWikiParentID(parentID))
	if err != nil {
		return 0, fmt.Errorf("max wiki section sort order: %w", err)
	}
	return n, nil
}

type wikiDocumentRepository struct {
	pool *Pool
}

func (p *Pool) WikiDocumentRepository() repositories.WikiDocumentRepository {
	return &wikiDocumentRepository{pool: p}
}

func (r *wikiDocumentRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *wikiDocumentRepository) Create(ctx context.Context, document entities.ValidatedWikiDocument) (*entities.WikiDocument, error) {
	_, err := r.q(ctx).CreateWikiDocument(ctx, dto.ToDbCreateWikiDocumentParams(document))
	if err != nil {
		return nil, fmt.Errorf("create wiki document: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, document.Value.ID())
}

func (r *wikiDocumentRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.WikiDocument, error) {
	row, err := r.q(ctx).GetDocumentById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get wiki document by id: %w", err)
	}
	return dto.FromDbWikiDocument(row), nil
}

func (r *wikiDocumentRepository) FindAllSummaries(ctx context.Context) ([]*entities.WikiDocument, error) {
	rows, err := r.q(ctx).ListAllDocumentSummaries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list wiki document summaries: %w", err)
	}
	return dto.FromDbWikiDocumentSummaryList(rows), nil
}

func (r *wikiDocumentRepository) Update(ctx context.Context, document entities.ValidatedWikiDocument) (*entities.WikiDocument, error) {
	if err := r.q(ctx).UpdateWikiDocument(ctx, dto.ToDbUpdateWikiDocumentParams(document)); err != nil {
		return nil, fmt.Errorf("update wiki document: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, document.Value.ID())
}

func (r *wikiDocumentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteWikiDocument(ctx, id); err != nil {
		return fmt.Errorf("delete wiki document: %w", err)
	}
	return nil
}

func (r *wikiDocumentRepository) DeleteBySectionIDs(ctx context.Context, sectionIDs []uuid.UUID) error {
	if len(sectionIDs) == 0 {
		return nil
	}
	if err := r.q(ctx).DeleteWikiDocumentsBySectionIDs(ctx, sectionIDs); err != nil {
		return fmt.Errorf("delete wiki documents by section: %w", err)
	}
	return nil
}

var (
	_ repositories.WikiSectionRepository  = (*wikiSectionRepository)(nil)
	_ repositories.WikiDocumentRepository = (*wikiDocumentRepository)(nil)
)
