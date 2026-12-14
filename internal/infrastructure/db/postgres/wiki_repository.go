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

type wikiSectionRepository struct {
	queries *db.Queries
}

func NewWikiSectionRepository(queries *db.Queries) repositories.WikiSectionRepository {
	return &wikiSectionRepository{queries: queries}
}

func (r *wikiSectionRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *wikiSectionRepository) Create(ctx context.Context, section entities.ValidatedWikiSection) (*entities.WikiSection, error) {
	s := section.Value
	_, err := r.q(ctx).CreateWikiSection(ctx, db.CreateWikiSectionParams{
		ID:        s.ID(),
		ParentID:  pgUUIDFromUUIDPtr(s.ParentID()),
		Title:     s.Title(),
		SortOrder: s.SortOrder(),
		CreatedAt: timestamptzFromTime(s.CreatedAt()),
		UpdatedAt: timestamptzFromTime(s.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, s.ID())
}

func (r *wikiSectionRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.WikiSection, error) {
	row, err := r.q(ctx).GetWikiSectionById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBWikiSection(row), nil
}

func (r *wikiSectionRepository) FindAll(ctx context.Context) ([]*entities.WikiSection, error) {
	rows, err := r.q(ctx).ListAllSections(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.WikiSection, len(rows))
	for i, row := range rows {
		out[i] = fromDBWikiSection(row)
	}
	return out, nil
}

func (r *wikiSectionRepository) Update(ctx context.Context, section entities.ValidatedWikiSection) (*entities.WikiSection, error) {
	s := section.Value
	err := r.q(ctx).UpdateWikiSection(ctx, db.UpdateWikiSectionParams{
		ID:        s.ID(),
		ParentID:  pgUUIDFromUUIDPtr(s.ParentID()),
		Title:     s.Title(),
		SortOrder: s.SortOrder(),
		UpdatedAt: timestamptzFromTime(s.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, s.ID())
}

func (r *wikiSectionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteWikiSection(ctx, id)
}

func (r *wikiSectionRepository) DeleteByIDs(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	return r.q(ctx).DeleteWikiSectionsByIDs(ctx, ids)
}

func (r *wikiSectionRepository) MaxSortOrderByParent(ctx context.Context, parentID *uuid.UUID) (int32, error) {
	return r.q(ctx).MaxSortOrderByParent(ctx, pgUUIDFromUUIDPtr(parentID))
}

func fromDBWikiSection(row db.WikiSection) *entities.WikiSection {
	return entities.NewWikiSection(
		entities.WikiSectionVariants{
			ParentID:  uuidPtrFromPgUUID(row.ParentID),
			Title:     row.Title,
			SortOrder: row.SortOrder,
		},
		entities.CreatedWikiSection(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

type wikiDocumentRepository struct {
	queries *db.Queries
}

func NewWikiDocumentRepository(queries *db.Queries) repositories.WikiDocumentRepository {
	return &wikiDocumentRepository{queries: queries}
}

func (r *wikiDocumentRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *wikiDocumentRepository) Create(ctx context.Context, document entities.ValidatedWikiDocument) (*entities.WikiDocument, error) {
	d := document.Value
	_, err := r.q(ctx).CreateWikiDocument(ctx, db.CreateWikiDocumentParams{
		ID:        d.ID(),
		SectionID: d.SectionID(),
		Title:     d.Title(),
		Content:   d.Content(),
		CreatedAt: timestamptzFromTime(d.CreatedAt()),
		UpdatedAt: timestamptzFromTime(d.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, d.ID())
}

func (r *wikiDocumentRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.WikiDocument, error) {
	row, err := r.q(ctx).GetDocumentById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBWikiDocument(row), nil
}

func (r *wikiDocumentRepository) FindAllSummaries(ctx context.Context) ([]*entities.WikiDocument, error) {
	rows, err := r.q(ctx).ListAllDocumentSummaries(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.WikiDocument, len(rows))
	for i, row := range rows {
		out[i] = fromDBWikiDocumentSummary(row)
	}
	return out, nil
}

func (r *wikiDocumentRepository) Update(ctx context.Context, document entities.ValidatedWikiDocument) (*entities.WikiDocument, error) {
	d := document.Value
	err := r.q(ctx).UpdateWikiDocument(ctx, db.UpdateWikiDocumentParams{
		ID:        d.ID(),
		Title:     d.Title(),
		Content:   d.Content(),
		UpdatedAt: timestamptzFromTime(d.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, d.ID())
}

func (r *wikiDocumentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteWikiDocument(ctx, id)
}

func (r *wikiDocumentRepository) DeleteBySectionIDs(ctx context.Context, sectionIDs []uuid.UUID) error {
	if len(sectionIDs) == 0 {
		return nil
	}
	return r.q(ctx).DeleteWikiDocumentsBySectionIDs(ctx, sectionIDs)
}

func fromDBWikiDocument(row db.WikiDocument) *entities.WikiDocument {
	return entities.NewWikiDocument(
		entities.WikiDocumentVariants{
			SectionID: row.SectionID,
			Title:     row.Title,
			Content:   row.Content,
		},
		entities.CreatedWikiDocument(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func fromDBWikiDocumentSummary(row db.ListAllDocumentSummariesRow) *entities.WikiDocument {
	return entities.NewWikiDocument(
		entities.WikiDocumentVariants{
			SectionID: row.SectionID,
			Title:     row.Title,
			Content:   entities.DefaultWikiDocumentContent,
		},
		entities.CreatedWikiDocument(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.UpdatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

var (
	_ repositories.WikiSectionRepository  = (*wikiSectionRepository)(nil)
	_ repositories.WikiDocumentRepository = (*wikiDocumentRepository)(nil)
)
