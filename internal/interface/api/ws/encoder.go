package ws

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/ws/dto"
)

type WikiEncoder func(ctx context.Context, event events.DomainEvent) ([]byte, error)

func NewSnapshotEncoder(snapshotUC interfaces.DashboardQueryUseCase) func(context.Context) ([]byte, error) {
	return func(ctx context.Context) ([]byte, error) {
		services, err := snapshotUC.ListServicesSnapshot(ctx)
		if err != nil {
			return nil, err
		}
		msg := dto.Message{
			Type: dto.MessageTypeServices,
			Data: dto.ServicesFromSnapshot(services),
		}
		return json.Marshal(msg)
	}
}

func NewServiceEncoder(snapshotUC interfaces.DashboardQueryUseCase) func(context.Context, uuid.UUID) ([]byte, error) {
	return func(ctx context.Context, serviceID uuid.UUID) ([]byte, error) {
		item, err := snapshotUC.GetServiceSnapshot(ctx, &query.GetServiceByIDQuery{ID: serviceID})
		if err != nil {
			return nil, err
		}
		msg := dto.ServiceMessage{
			Type: dto.MessageTypeService,
			Data: dto.ServiceFromSnapshot(item),
		}
		return json.Marshal(msg)
	}
}

func NewWikiEncoder(wikiUC interfaces.WikiUseCase) WikiEncoder {
	return func(ctx context.Context, event events.DomainEvent) ([]byte, error) {
		switch e := event.(type) {
		case events.WikiDocumentUpdated:
			item, err := wikiUC.GetDocument(ctx, &query.GetWikiDocumentByIDQuery{ID: e.DocumentID()})
			if err != nil {
				return nil, err
			}
			msg := dto.WikiDocumentMessage{
				Type: dto.MessageTypeWikiDocument,
				Data: dto.WikiDocumentFromResult(item),
			}
			return json.Marshal(msg)
		case events.WikiDocumentDeleted:
			msg := dto.WikiDocumentDeletedMessage{
				Type: dto.MessageTypeWikiDocumentDeleted,
				Data: dto.WikiID{ID: e.DocumentID().String()},
			}
			return json.Marshal(msg)
		case events.WikiTreeUpdated:
			tree, err := wikiUC.Tree(ctx)
			if err != nil {
				return nil, err
			}
			msg := dto.WikiTreeMessage{
				Type: dto.MessageTypeWikiTree,
				Data: dto.WikiTreeFromResult(tree),
			}
			return json.Marshal(msg)
		default:
			return nil, nil
		}
	}
}
