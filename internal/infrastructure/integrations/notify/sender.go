package notify

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type sender struct {
	repo   repositories.PushSubscriptionRepository
	client repositories.NotifyClient
}

func NewSender(
	repo repositories.PushSubscriptionRepository,
	client repositories.NotifyClient,
) repositories.PushNotifier {
	return &sender{repo: repo, client: client}
}

func (s *sender) NotifyStatusChanged(ctx context.Context, event repositories.StatusChangedEvent) error {
	return s.sendPayload(ctx, repositories.NotifyPushMessage{
		Title: "Статус сервиса изменён",
		Body:  fmt.Sprintf("%s: %s → %s", event.ServiceName, event.PreviousStatus, event.Status),
		Data: map[string]string{
			"service_id": event.ServiceID.String(),
			"url":        "/services/" + event.ServiceID.String(),
		},
	})
}

func (s *sender) NotifyAlert(ctx context.Context, event events.ServiceAlert) error {
	title := "Статус сервиса изменён"
	if event.IsRecovery() {
		title = "Сервис восстановлен"
	}
	return s.sendPayload(ctx, repositories.NotifyPushMessage{
		Title: title,
		Body:  fmt.Sprintf("%s: %s → %s", event.ServiceName, event.PreviousStatus, event.Status),
		Data: map[string]string{
			"service_id": event.ServiceID.String(),
			"url":        "/services/" + event.ServiceID.String(),
		},
	})
}

func (s *sender) NotifyDuty(ctx context.Context, event events.DutyReminderRequested) error {
	parts := make([]string, 0, len(event.Assignments))
	for _, a := range event.Assignments {
		parts = append(parts, fmt.Sprintf("%s: %s", dutyRoleLabel(a.Role), a.DisplayName))
	}
	body := strings.Join(parts, ", ")
	if body == "" {
		body = event.DateLabel
	}
	return s.sendPayload(ctx, repositories.NotifyPushMessage{
		Title: "Дежурные на сегодня",
		Body:  body,
		Data: map[string]string{
			"url": "/duty",
		},
	})
}

func (s *sender) sendPayload(ctx context.Context, msg repositories.NotifyPushMessage) error {
	if s.client == nil || !s.client.Enabled() {
		return nil
	}

	subs, err := s.repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list push subscriptions: %w", err)
	}
	if len(subs) == 0 {
		return nil
	}

	for _, sub := range subs {
		if err := s.sendOne(ctx, sub, msg); err != nil {
			slog.Warn("notify push send failed",
				slog.String("endpoint", sub.Endpoint()),
				logs.Error(err),
			)
		}
	}
	return nil
}

func (s *sender) sendOne(
	ctx context.Context,
	sub *entities.PushSubscription,
	msg repositories.NotifyPushMessage,
) error {
	id := sub.NotifySubscriptionID()
	if id == uuid.Nil {
		registered, err := s.client.Subscribe(ctx, repositories.NotifySubscribeInput{
			Endpoint:  sub.Endpoint(),
			P256dh:    sub.P256dh(),
			Auth:      sub.Auth(),
			UserAgent: sub.UserAgent(),
		})
		if err != nil {
			return fmt.Errorf("lazy notify subscribe: %w", err)
		}
		parsed, err := uuid.Parse(registered)
		if err != nil {
			return fmt.Errorf("parse notify subscription id: %w", err)
		}
		id = parsed
		if err := s.repo.SetNotifySubscriptionID(ctx, sub.Endpoint(), id); err != nil {
			slog.Warn("persist notify subscription id failed",
				slog.String("endpoint", sub.Endpoint()),
				logs.Error(err),
			)
		}
	}

	if err := s.client.Send(ctx, id.String(), msg); err != nil {
		return fmt.Errorf("send notify push: %w", err)
	}
	return nil
}

func dutyRoleLabel(role entities.DutyMemberRole) string {
	switch role {
	case entities.DutyMemberRoleDev:
		return "Разработчик"
	case entities.DutyMemberRoleQA:
		return "QA"
	default:
		return string(role)
	}
}

var _ repositories.PushNotifier = (*sender)(nil)
