package common

import (
	"time"

	"github.com/google/uuid"
)

type WikiSectionResult struct {
	ID        uuid.UUID
	ParentID  *uuid.UUID
	Title     string
	SortOrder int32
	CreatedAt time.Time
	UpdatedAt time.Time
}

type WikiDocumentResult struct {
	ID        uuid.UUID
	SectionID uuid.UUID
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type WikiDocumentSummaryResult struct {
	ID        uuid.UUID
	SectionID uuid.UUID
	Title     string
	UpdatedAt time.Time
}

type WikiTreeResult struct {
	Sections  []*WikiSectionResult
	Documents []*WikiDocumentSummaryResult
}
