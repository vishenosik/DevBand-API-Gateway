package mapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func WikiSectionFromEntity(s *entities.WikiSection) *common.WikiSectionResult {
	if s == nil {
		return nil
	}
	return &common.WikiSectionResult{
		ID:        s.ID(),
		ParentID:  s.ParentID(),
		Title:     s.Title(),
		SortOrder: s.SortOrder(),
		CreatedAt: s.CreatedAt(),
		UpdatedAt: s.UpdatedAt(),
	}
}

func WikiDocumentFromEntity(d *entities.WikiDocument) *common.WikiDocumentResult {
	if d == nil {
		return nil
	}
	return &common.WikiDocumentResult{
		ID:        d.ID(),
		SectionID: d.SectionID(),
		Title:     d.Title(),
		Content:   d.Content(),
		CreatedAt: d.CreatedAt(),
		UpdatedAt: d.UpdatedAt(),
	}
}

func WikiDocumentSummaryFromEntity(d *entities.WikiDocument) *common.WikiDocumentSummaryResult {
	if d == nil {
		return nil
	}
	return &common.WikiDocumentSummaryResult{
		ID:        d.ID(),
		SectionID: d.SectionID(),
		Title:     d.Title(),
		UpdatedAt: d.UpdatedAt(),
	}
}

func WikiTreeFromEntities(sections []*entities.WikiSection, documents []*entities.WikiDocument) *common.WikiTreeResult {
	out := &common.WikiTreeResult{
		Sections:  make([]*common.WikiSectionResult, len(sections)),
		Documents: make([]*common.WikiDocumentSummaryResult, len(documents)),
	}
	for i, section := range sections {
		out.Sections[i] = WikiSectionFromEntity(section)
	}
	for i, document := range documents {
		out.Documents[i] = WikiDocumentSummaryFromEntity(document)
	}
	return out
}
