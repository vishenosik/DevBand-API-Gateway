package gqlmapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func WikiSection(s *common.WikiSectionResult) *generated.WikiSection {
	if s == nil {
		return nil
	}
	return &generated.WikiSection{
		ID:        s.ID.String(),
		ParentID:  uuidPtrToStringPtr(s.ParentID),
		Title:     s.Title,
		SortOrder: int(s.SortOrder),
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func WikiSections(items []*common.WikiSectionResult) []*generated.WikiSection {
	out := make([]*generated.WikiSection, len(items))
	for i, item := range items {
		out[i] = WikiSection(item)
	}
	return out
}

func WikiDocument(d *common.WikiDocumentResult) *generated.WikiDocument {
	if d == nil {
		return nil
	}
	return &generated.WikiDocument{
		ID:        d.ID.String(),
		SectionID: d.SectionID.String(),
		Title:     d.Title,
		Content:   d.Content,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func WikiDocumentSummary(d *common.WikiDocumentSummaryResult) *generated.WikiDocumentSummary {
	if d == nil {
		return nil
	}
	return &generated.WikiDocumentSummary{
		ID:        d.ID.String(),
		SectionID: d.SectionID.String(),
		Title:     d.Title,
		UpdatedAt: d.UpdatedAt,
	}
}

func WikiDocumentSummaries(items []*common.WikiDocumentSummaryResult) []*generated.WikiDocumentSummary {
	out := make([]*generated.WikiDocumentSummary, len(items))
	for i, item := range items {
		out[i] = WikiDocumentSummary(item)
	}
	return out
}

func WikiTree(tree *common.WikiTreeResult) *generated.WikiTree {
	if tree == nil {
		return &generated.WikiTree{
			Sections:  []*generated.WikiSection{},
			Documents: []*generated.WikiDocumentSummary{},
		}
	}
	return &generated.WikiTree{
		Sections:  WikiSections(tree.Sections),
		Documents: WikiDocumentSummaries(tree.Documents),
	}
}
