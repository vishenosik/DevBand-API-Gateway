package repositories

import (
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
)

type EventPub interface {
	Publish(events.DomainEvent) error
}

type EventSub interface {
	Listen() <-chan events.DomainEvent
}
