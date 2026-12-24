package dto

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbCreateWikiSectionParams(section entities.ValidatedWikiSection) db.CreateWikiSectionParams {
	s := section.Value
	return db.CreateWikiSectionParams{
		ID:        s.ID(),
		ParentID:  pgUUIDFromUUIDPtr(s.ParentID()),
		Title:     s.Title(),
		SortOrder: s.SortOrder(),
		CreatedAt: timestamptzFromTime(s.CreatedAt()),
		UpdatedAt: timestamptzFromTime(s.UpdatedAt()),
	}
}

func ToDbUpdateWikiSectionParams(section entities.ValidatedWikiSection) db.UpdateWikiSectionParams {
	s := section.Value
	return db.UpdateWikiSectionParams{
		ID:        s.ID(),
		ParentID:  pgUUIDFromUUIDPtr(s.ParentID()),
		Title:     s.Title(),
		SortOrder: s.SortOrder(),
		UpdatedAt: timestamptzFromTime(s.UpdatedAt()),
	}
}

func ToDbWikiParentID(parentID *uuid.UUID) pgtype.UUID {
	return pgUUIDFromUUIDPtr(parentID)
}

func FromDbWikiSection(row db.WikiSection) *entities.WikiSection {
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

func FromDbWikiSectionList(rows []db.WikiSection) []*entities.WikiSection {
	out := make([]*entities.WikiSection, len(rows))
	for i, row := range rows {
		out[i] = FromDbWikiSection(row)
	}
	return out
}

func ToDbCreateWikiDocumentParams(document entities.ValidatedWikiDocument) db.CreateWikiDocumentParams {
	d := document.Value
	return db.CreateWikiDocumentParams{
		ID:        d.ID(),
		SectionID: d.SectionID(),
		Title:     d.Title(),
		Content:   d.Content(),
		CreatedAt: timestamptzFromTime(d.CreatedAt()),
		UpdatedAt: timestamptzFromTime(d.UpdatedAt()),
	}
}

func ToDbUpdateWikiDocumentParams(document entities.ValidatedWikiDocument) db.UpdateWikiDocumentParams {
	d := document.Value
	return db.UpdateWikiDocumentParams{
		ID:        d.ID(),
		Title:     d.Title(),
		Content:   d.Content(),
		UpdatedAt: timestamptzFromTime(d.UpdatedAt()),
	}
}

func FromDbWikiDocument(row db.WikiDocument) *entities.WikiDocument {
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

func FromDbWikiDocumentSummary(row db.ListAllDocumentSummariesRow) *entities.WikiDocument {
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

func FromDbWikiDocumentSummaryList(rows []db.ListAllDocumentSummariesRow) []*entities.WikiDocument {
	out := make([]*entities.WikiDocument, len(rows))
	for i, row := range rows {
		out[i] = FromDbWikiDocumentSummary(row)
	}
	return out
}
