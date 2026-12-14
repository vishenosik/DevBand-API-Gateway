package dto

import "github.com/vishenosik/devband-api-gateway/internal/app/common"

const (
	MessageTypeWikiTree            = "wiki_tree"
	MessageTypeWikiDocument        = "wiki_document"
	MessageTypeWikiDocumentDeleted = "wiki_document_deleted"
)

type WikiTreeMessage struct {
	Type string   `json:"type"`
	Data WikiTree `json:"data"`
}

type WikiTree struct {
	Sections  []WikiSection         `json:"sections"`
	Documents []WikiDocumentSummary `json:"documents"`
}

type WikiSection struct {
	ID        string  `json:"id"`
	ParentID  *string `json:"parent_id"`
	Title     string  `json:"title"`
	SortOrder int32   `json:"sort_order"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type WikiDocumentSummary struct {
	ID        string `json:"id"`
	SectionID string `json:"section_id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updated_at"`
}

type WikiDocument struct {
	ID        string `json:"id"`
	SectionID string `json:"section_id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type WikiDocumentMessage struct {
	Type string       `json:"type"`
	Data WikiDocument `json:"data"`
}

type WikiDocumentDeletedMessage struct {
	Type string `json:"type"`
	Data WikiID `json:"data"`
}

type WikiID struct {
	ID string `json:"id"`
}

func WikiTreeFromResult(tree *common.WikiTreeResult) WikiTree {
	if tree == nil {
		return WikiTree{
			Sections:  []WikiSection{},
			Documents: []WikiDocumentSummary{},
		}
	}
	sections := make([]WikiSection, len(tree.Sections))
	for i, section := range tree.Sections {
		sections[i] = WikiSectionFromResult(section)
	}
	documents := make([]WikiDocumentSummary, len(tree.Documents))
	for i, document := range tree.Documents {
		documents[i] = WikiDocumentSummaryFromResult(document)
	}
	return WikiTree{
		Sections:  sections,
		Documents: documents,
	}
}

func WikiSectionFromResult(s *common.WikiSectionResult) WikiSection {
	if s == nil {
		return WikiSection{}
	}
	return WikiSection{
		ID:        s.ID.String(),
		ParentID:  uuidPtrToStringPtr(s.ParentID),
		Title:     s.Title,
		SortOrder: s.SortOrder,
		CreatedAt: formatTime(s.CreatedAt),
		UpdatedAt: formatTime(s.UpdatedAt),
	}
}

func WikiDocumentSummaryFromResult(d *common.WikiDocumentSummaryResult) WikiDocumentSummary {
	if d == nil {
		return WikiDocumentSummary{}
	}
	return WikiDocumentSummary{
		ID:        d.ID.String(),
		SectionID: d.SectionID.String(),
		Title:     d.Title,
		UpdatedAt: formatTime(d.UpdatedAt),
	}
}

func WikiDocumentFromResult(d *common.WikiDocumentResult) WikiDocument {
	if d == nil {
		return WikiDocument{}
	}
	return WikiDocument{
		ID:        d.ID.String(),
		SectionID: d.SectionID.String(),
		Title:     d.Title,
		Content:   d.Content,
		CreatedAt: formatTime(d.CreatedAt),
		UpdatedAt: formatTime(d.UpdatedAt),
	}
}
