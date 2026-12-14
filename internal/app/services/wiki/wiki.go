package wiki

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/mapper"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type useCase struct {
	sections  repositories.WikiSectionRepository
	documents repositories.WikiDocumentRepository
	tx        repositories.TxManager
}

func New(
	sections repositories.WikiSectionRepository,
	documents repositories.WikiDocumentRepository,
	tx repositories.TxManager,
) interfaces.WikiUseCase {
	return &useCase{
		sections:  sections,
		documents: documents,
		tx:        tx,
	}
}

func (uc *useCase) Tree(ctx context.Context) (*common.WikiTreeResult, error) {
	sections, err := uc.sections.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list wiki sections: %w", err)
	}
	documents, err := uc.documents.FindAllSummaries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list wiki documents: %w", err)
	}
	return mapper.WikiTreeFromEntities(sections, documents), nil
}

func (uc *useCase) GetDocument(ctx context.Context, q *query.GetWikiDocumentByIDQuery) (*common.WikiDocumentResult, error) {
	item, err := uc.documents.FindByID(ctx, q.ID)
	if err != nil {
		return nil, err
	}
	return mapper.WikiDocumentFromEntity(item), nil
}

func (uc *useCase) CreateSection(ctx context.Context, cmd *command.CreateWikiSectionCommand) (*common.WikiSectionResult, error) {
	if err := uc.ensureParentExists(ctx, cmd.ParentID); err != nil {
		return nil, err
	}

	maxOrder, err := uc.sections.MaxSortOrderByParent(ctx, cmd.ParentID)
	if err != nil {
		return nil, fmt.Errorf("max wiki section sort order: %w", err)
	}

	entity := entities.NewWikiSection(entities.WikiSectionVariants{
		ParentID:  cmd.ParentID,
		Title:     cmd.Title,
		SortOrder: maxOrder + 1,
	})
	if err := uc.ensureAcyclicParent(ctx, entity.ID(), cmd.ParentID); err != nil {
		return nil, err
	}

	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate wiki section: %w", err)
	}

	created, err := uc.sections.Create(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("create wiki section: %w", err)
	}
	return mapper.WikiSectionFromEntity(created), nil
}

func (uc *useCase) UpdateSection(ctx context.Context, cmd *command.UpdateWikiSectionCommand) (*common.WikiSectionResult, error) {
	current, err := uc.sections.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	if err := current.Update(entities.WikiSectionVariants{
		ParentID:  current.ParentID(),
		Title:     cmd.Title,
		SortOrder: current.SortOrder(),
	}); err != nil {
		return nil, fmt.Errorf("validate wiki section: %w", err)
	}
	validated, err := entities.NewValidated(current)
	if err != nil {
		return nil, fmt.Errorf("validate wiki section: %w", err)
	}
	updated, err := uc.sections.Update(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("update wiki section: %w", err)
	}
	return mapper.WikiSectionFromEntity(updated), nil
}

func (uc *useCase) DeleteSection(ctx context.Context, cmd *command.DeleteWikiSectionCommand) (*common.DeleteResult, error) {
	var result *common.DeleteResult
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := uc.sections.FindByID(ctx, cmd.ID); err != nil {
			return err
		}
		all, err := uc.sections.FindAll(ctx)
		if err != nil {
			return fmt.Errorf("list wiki sections: %w", err)
		}
		ids := descendantIDs(all, cmd.ID)
		if err := uc.documents.DeleteBySectionIDs(ctx, ids); err != nil {
			return fmt.Errorf("delete wiki documents by sections: %w", err)
		}
		if err := uc.sections.DeleteByIDs(ctx, ids); err != nil {
			return fmt.Errorf("delete wiki sections: %w", err)
		}
		result = &common.DeleteResult{Success: true}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *useCase) CreateDocument(ctx context.Context, cmd *command.CreateWikiDocumentCommand) (*common.WikiDocumentResult, error) {
	if _, err := uc.sections.FindByID(ctx, cmd.SectionID); err != nil {
		return nil, err
	}

	content := cmd.Content
	if strings.TrimSpace(content) == "" {
		content = entities.DefaultWikiDocumentContent
	}

	entity := entities.NewWikiDocument(entities.WikiDocumentVariants{
		SectionID: cmd.SectionID,
		Title:     cmd.Title,
		Content:   content,
	})
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate wiki document: %w", err)
	}
	created, err := uc.documents.Create(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("create wiki document: %w", err)
	}
	return mapper.WikiDocumentFromEntity(created), nil
}

func (uc *useCase) UpdateDocument(ctx context.Context, cmd *command.UpdateWikiDocumentCommand) (*common.WikiDocumentResult, error) {
	current, err := uc.documents.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	variants := entities.WikiDocumentVariants{
		SectionID: current.SectionID(),
		Title:     current.Title(),
		Content:   current.Content(),
	}
	if cmd.Title != nil {
		variants.Title = *cmd.Title
	}
	if cmd.Content != nil {
		variants.Content = *cmd.Content
	}
	if err := current.Update(variants); err != nil {
		return nil, fmt.Errorf("validate wiki document: %w", err)
	}
	validated, err := entities.NewValidated(current)
	if err != nil {
		return nil, fmt.Errorf("validate wiki document: %w", err)
	}
	updated, err := uc.documents.Update(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("update wiki document: %w", err)
	}
	return mapper.WikiDocumentFromEntity(updated), nil
}

func (uc *useCase) DeleteDocument(ctx context.Context, cmd *command.DeleteWikiDocumentCommand) (*common.DeleteResult, error) {
	if _, err := uc.documents.FindByID(ctx, cmd.ID); err != nil {
		return nil, err
	}
	if err := uc.documents.Delete(ctx, cmd.ID); err != nil {
		return nil, fmt.Errorf("delete wiki document: %w", err)
	}
	return &common.DeleteResult{Success: true}, nil
}

func (uc *useCase) ensureParentExists(ctx context.Context, parentID *uuid.UUID) error {
	if parentID == nil {
		return nil
	}
	if _, err := uc.sections.FindByID(ctx, *parentID); err != nil {
		return err
	}
	return nil
}

func (uc *useCase) ensureAcyclicParent(ctx context.Context, sectionID uuid.UUID, parentID *uuid.UUID) error {
	if parentID == nil {
		return nil
	}
	if *parentID == sectionID {
		return xerrors.WikiParentCycleError()
	}
	all, err := uc.sections.FindAll(ctx)
	if err != nil {
		return fmt.Errorf("list wiki sections: %w", err)
	}
	for _, id := range descendantIDs(all, sectionID) {
		if id == *parentID {
			return xerrors.WikiParentCycleError()
		}
	}
	return nil
}

func descendantIDs(all []*entities.WikiSection, root uuid.UUID) []uuid.UUID {
	children := make(map[uuid.UUID][]uuid.UUID, len(all))
	for _, section := range all {
		parentID := section.ParentID()
		if parentID == nil {
			continue
		}
		children[*parentID] = append(children[*parentID], section.ID())
	}

	out := make([]uuid.UUID, 0, len(all))
	var walk func(uuid.UUID)
	walk = func(id uuid.UUID) {
		out = append(out, id)
		for _, childID := range children[id] {
			walk(childID)
		}
	}
	walk(root)
	return out
}

var _ interfaces.WikiUseCase = (*useCase)(nil)
