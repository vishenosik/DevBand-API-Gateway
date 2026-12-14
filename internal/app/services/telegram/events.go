package telegram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

func (s *service) listenEvents(ctx context.Context, eventSub repositories.EventSub) {
	for event := range eventSub.Listen() {
		s.handleEvent(ctx, event)
	}
}

func (s *service) handleEvent(ctx context.Context, event events.DomainEvent) {
	switch e := event.(type) {
	case events.ServiceAlert:
		if err := s.NotifyAlert(ctx, e); err != nil {
			s.log.WarnContext(ctx, "telegram notify alert",
				slog.String("service_id", e.ServiceID.String()),
				logs.Error(err),
			)
		}
	case events.DutyReminderRequested:
		if err := s.NotifyDuty(ctx, e); err != nil {
			s.log.WarnContext(ctx, "telegram notify duty", logs.Error(err))
		}
	default:
		return
	}
}

func (s *service) NotifyAlert(ctx context.Context, event events.ServiceAlert) error {
	if s.client == nil {
		return nil
	}

	tpl, err := s.templates.FindByPurpose(ctx, entities.TelegramTemplatePurposeStatusChanged)
	if err != nil {
		if errors.Is(err, xerrors.ErrNotFound) {
			s.log.DebugContext(ctx, "telegram skipped: template not found")
			return nil
		}
		return err
	}
	if !tpl.Enabled() {
		return nil
	}

	text, err := RenderTemplate(tpl.Body(), templateDataFromAlert(event))
	if err != nil {
		s.log.WarnContext(ctx, "telegram template render skipped", logs.Error(err))
		return nil
	}
	if text == "" {
		return nil
	}

	chats, err := s.chats.ListEnabled(ctx)
	if err != nil {
		return fmt.Errorf("list telegram chats: %w", err)
	}
	for _, chat := range chats {
		if err := s.sendMessage(ctx, chat.ChatID(), text); err != nil {
			s.log.WarnContext(ctx, "telegram send failed",
				slog.Int64("chat_id", chat.ChatID()),
				logs.Error(err),
			)
		}
	}
	return nil
}

func (s *service) NotifyDuty(ctx context.Context, event events.DutyReminderRequested) error {
	if s.client == nil {
		return nil
	}

	text, err := s.renderDutyMessage(ctx, dutyTemplateFromEvent(event))
	if err != nil {
		return err
	}
	if text == "" {
		return nil
	}

	chats, err := s.chats.ListEnabled(ctx)
	if err != nil {
		return fmt.Errorf("list telegram chats: %w", err)
	}
	for _, chat := range chats {
		if err := s.sendHTMLMessage(ctx, chat.ChatID(), text); err != nil {
			s.log.WarnContext(ctx, "telegram duty send failed",
				slog.Int64("chat_id", chat.ChatID()),
				logs.Error(err),
			)
		}
	}
	return nil
}

func (s *service) renderDutyMessage(ctx context.Context, data entities.DutyTemplateData) (string, error) {
	body := fallbackDutyTemplate
	tpl, err := s.templates.FindByPurpose(ctx, entities.TelegramTemplatePurposeDutyReminder)
	if err != nil {
		if !errors.Is(err, xerrors.ErrNotFound) {
			return "", err
		}
	} else if tpl.Enabled() && strings.TrimSpace(tpl.Body()) != "" {
		body = tpl.Body()
	}

	text, err := RenderTemplate(body, data)
	if err != nil {
		s.log.WarnContext(ctx, "telegram duty template render fallback", logs.Error(err))
		text, err = RenderTemplate(fallbackDutyTemplate, data)
		if err != nil {
			return "", err
		}
	}
	return text, nil
}

func templateDataFromAlert(event events.ServiceAlert) entities.TemplateData {
	return entities.TemplateData{
		EventID:             event.EventID().String(),
		ServiceID:           event.ServiceID.String(),
		ServiceName:         event.ServiceName,
		Status:              string(event.Status),
		PreviousStatus:      string(event.PreviousStatus),
		Severity:            event.Severity,
		FailedProbes:        event.FailedProbes,
		ActiveProbe:         event.ActiveProbe,
		CheckedAt:           event.OccurredAt().UTC(),
		ConsecutiveFailures: event.ConsecutiveFailures,
		IsRecovery:          event.IsRecovery(),
		IsDown:              event.Status == entities.ServiceStatusDown,
		FailedProbesList:    strings.Join(event.FailedProbes, ", "),
	}
}
