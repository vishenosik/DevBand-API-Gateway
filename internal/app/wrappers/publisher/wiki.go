package publisher

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type wikiUseCase struct {
	interfaces.WikiUseCase
	pub repositories.EventPub
}

func NewWikiUseCase(inner interfaces.WikiUseCase, pub repositories.EventPub) interfaces.WikiUseCase {
	return &wikiUseCase{
		WikiUseCase: inner,
		pub:         pub,
	}
}

func (uc *wikiUseCase) CreateSection(ctx context.Context, cmd *command.CreateWikiSectionCommand) (*common.WikiSectionResult, error) {
	result, err := uc.WikiUseCase.CreateSection(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishTreeUpdated(); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *wikiUseCase) UpdateSection(ctx context.Context, cmd *command.UpdateWikiSectionCommand) (*common.WikiSectionResult, error) {
	result, err := uc.WikiUseCase.UpdateSection(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishTreeUpdated(); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *wikiUseCase) DeleteSection(ctx context.Context, cmd *command.DeleteWikiSectionCommand) (*common.DeleteResult, error) {
	result, err := uc.WikiUseCase.DeleteSection(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishTreeUpdated(); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *wikiUseCase) CreateDocument(ctx context.Context, cmd *command.CreateWikiDocumentCommand) (*common.WikiDocumentResult, error) {
	result, err := uc.WikiUseCase.CreateDocument(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishDocumentUpdated(result.ID); err != nil {
		return result, err
	}
	if err := uc.publishTreeUpdated(); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *wikiUseCase) UpdateDocument(ctx context.Context, cmd *command.UpdateWikiDocumentCommand) (*common.WikiDocumentResult, error) {
	result, err := uc.WikiUseCase.UpdateDocument(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishDocumentUpdated(result.ID); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *wikiUseCase) DeleteDocument(ctx context.Context, cmd *command.DeleteWikiDocumentCommand) (*common.DeleteResult, error) {
	result, err := uc.WikiUseCase.DeleteDocument(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishDocumentDeleted(cmd.ID); err != nil {
		return result, err
	}
	if err := uc.publishTreeUpdated(); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *wikiUseCase) publishDocumentUpdated(id uuid.UUID) error {
	if err := uc.pub.Publish(events.NewWikiDocumentUpdated(id)); err != nil {
		return fmt.Errorf("publish wiki.document.updated: %w", err)
	}
	return nil
}

func (uc *wikiUseCase) publishDocumentDeleted(id uuid.UUID) error {
	if err := uc.pub.Publish(events.NewWikiDocumentDeleted(id)); err != nil {
		return fmt.Errorf("publish wiki.document.deleted: %w", err)
	}
	return nil
}

func (uc *wikiUseCase) publishTreeUpdated() error {
	if err := uc.pub.Publish(events.NewWikiTreeUpdated()); err != nil {
		return fmt.Errorf("publish wiki.tree.updated: %w", err)
	}
	return nil
}

var _ interfaces.WikiUseCase = (*wikiUseCase)(nil)
