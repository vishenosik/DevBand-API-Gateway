package webpush

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	webpushlib "github.com/SherClockHolmes/webpush-go"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type sender struct {
	repo       repositories.PushSubscriptionRepository
	publicKey  string
	privateKey string
	subject    string
}

func NewSender(
	repo repositories.PushSubscriptionRepository,
	cfg config.PushConfig,
) repositories.PushNotifier {
	subject := normalizeVAPIDSubject(cfg.VAPIDSubject)
	if cfg.VAPIDPublicKey != "" && cfg.VAPIDPrivateKey != "" {
		logVAPIDKeyPairWarning(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey)
		if cfg.VAPIDSubject != subject {
			slog.Info("VAPID subject normalized for web push",
				slog.String("configured", cfg.VAPIDSubject),
				slog.String("effective", subject),
			)
		}
	}

	return &sender{
		repo:       repo,
		publicKey:  cfg.VAPIDPublicKey,
		privateKey: cfg.VAPIDPrivateKey,
		subject:    subject,
	}
}

type notificationPayload struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	ServiceID string `json:"service_id"`
	URL       string `json:"url"`
}

func (s *sender) NotifyStatusChanged(ctx context.Context, event repositories.StatusChangedEvent) error {
	return s.sendPayload(ctx, notificationPayload{
		Title:     "Статус сервиса изменён",
		Body:      fmt.Sprintf("%s: %s → %s", event.ServiceName, event.PreviousStatus, event.Status),
		ServiceID: event.ServiceID.String(),
		URL:       "/services/" + event.ServiceID.String(),
	})
}

func (s *sender) NotifyAlert(ctx context.Context, event events.ServiceAlert) error {
	title := "Статус сервиса изменён"
	if event.IsRecovery() {
		title = "Сервис восстановлен"
	}
	return s.sendPayload(ctx, notificationPayload{
		Title:     title,
		Body:      fmt.Sprintf("%s: %s → %s", event.ServiceName, event.PreviousStatus, event.Status),
		ServiceID: event.ServiceID.String(),
		URL:       "/services/" + event.ServiceID.String(),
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
	return s.sendPayload(ctx, notificationPayload{
		Title:     "Дежурные на сегодня",
		Body:      body,
		ServiceID: "",
		URL:       "/duty",
	})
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

func (s *sender) sendPayload(ctx context.Context, payload notificationPayload) error {
	if s.publicKey == "" || s.privateKey == "" {
		slog.Debug("web push skipped: VAPID keys not configured")
		return nil
	}

	subs, err := s.repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list push subscriptions: %w", err)
	}
	if len(subs) == 0 {
		return nil
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal push payload: %w", err)
	}

	for _, sub := range subs {
		if err := s.sendOne(ctx, sub, body); err != nil {
			slog.Warn("web push send failed",
				slog.String("endpoint", sub.Endpoint()),
				logs.Error(err),
			)
		}
	}
	return nil
}

func (s *sender) sendOne(ctx context.Context, sub *entities.PushSubscription, payload []byte) error {
	resp, err := webpushlib.SendNotificationWithContext(ctx, payload, &webpushlib.Subscription{
		Endpoint: sub.Endpoint(),
		Keys: webpushlib.Keys{
			P256dh: sub.P256dh(),
			Auth:   sub.Auth(),
		},
	}, &webpushlib.Options{
		Subscriber:      s.subject,
		VAPIDPublicKey:  s.publicKey,
		VAPIDPrivateKey: s.privateKey,
		TTL:             60,
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusGone || resp.StatusCode == http.StatusNotFound {
		if delErr := s.repo.DeleteByEndpoint(ctx, sub.Endpoint()); delErr != nil {
			return fmt.Errorf("delete expired subscription: %w", delErr)
		}
		return nil
	}
	if resp.StatusCode == http.StatusForbidden {
		body := readResponseBody(resp)
		if delErr := s.repo.DeleteByEndpoint(ctx, sub.Endpoint()); delErr != nil {
			return fmt.Errorf("delete rejected subscription: %w", delErr)
		}
		return fmt.Errorf("push provider status 403 (subscription removed, client must re-subscribe)%s", body)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("push provider status %d%s", resp.StatusCode, readResponseBody(resp))
	}
	return nil
}

func readResponseBody(resp *http.Response) string {
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	if err != nil || len(body) == 0 {
		return ""
	}
	return ": " + strings.TrimSpace(string(body))
}

var _ repositories.PushNotifier = (*sender)(nil)
