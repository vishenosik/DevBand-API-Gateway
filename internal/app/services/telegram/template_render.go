package telegram

import (
	"bytes"
	"fmt"
	"html"
	"strings"
	"text/template"
	"time"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
)

const fallbackDutyTemplate = `🔔 Дежурство на {{.DateLabel}}
{{range .Assignments}}
• {{.RoleLabel}}: {{.TelegramMention}} ({{.DisplayName}})
{{- end}}`

func RenderTemplate[T any](body string, data T) (string, error) {
	tpl, err := template.New("telegram").Parse(body)
	if err != nil {
		return "", fmt.Errorf("parse telegram template: %w", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute telegram template: %w", err)
	}
	return strings.TrimSpace(buf.String()), nil
}

func SampleTemplateData() entities.TemplateData {
	return entities.TemplateData{
		EventID:             "00000000-0000-0000-0000-000000000001",
		ServiceID:           "00000000-0000-0000-0000-000000000002",
		ServiceName:         "api-gateway",
		Status:              string(entities.ServiceStatusDown),
		PreviousStatus:      string(entities.ServiceStatusHealthy),
		Severity:            "error",
		FailedProbes:        []string{"https://example.com/health"},
		ActiveProbe:         "",
		CheckedAt:           time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
		ConsecutiveFailures: 2,
		IsRecovery:          false,
		IsDown:              true,
		FailedProbesList:    "https://example.com/health",
	}
}

func SampleDutyTemplateData() entities.DutyTemplateData {
	return entities.DutyTemplateData{
		DateLabel: "01.06.2024",
		Assignments: []entities.DutyTemplateAssignment{
			{
				RoleLabel:       "Разработчик",
				TelegramMention: "@dev_user",
				DisplayName:     "Иван Иванов",
			},
			{
				RoleLabel:       "QA",
				TelegramMention: "Пётр Петров",
				DisplayName:     "Пётр Петров",
			},
		},
	}
}

func renderForPurpose(purpose entities.TelegramTemplatePurpose, body string) (string, error) {
	if purpose == entities.TelegramTemplatePurposeDutyReminder {
		return RenderTemplate(body, SampleDutyTemplateData())
	}
	return RenderTemplate(body, SampleTemplateData())
}

func roleLabel(role entities.DutyMemberRole) string {
	switch role {
	case entities.DutyMemberRoleDev:
		return "Разработчик"
	case entities.DutyMemberRoleQA:
		return "QA"
	default:
		return string(role)
	}
}

func telegramMention(username, displayName string) string {
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	if username != "" {
		return "@" + username
	}
	return html.EscapeString(displayName)
}

func dutyTemplateFromEvent(event events.DutyReminderRequested) entities.DutyTemplateData {
	assignments := make([]entities.DutyTemplateAssignment, 0, len(event.Assignments))
	for _, a := range event.Assignments {
		assignments = append(assignments, entities.DutyTemplateAssignment{
			RoleLabel:       roleLabel(a.Role),
			TelegramMention: telegramMention(a.TelegramUsername, a.DisplayName),
			DisplayName:     html.EscapeString(a.DisplayName),
		})
	}
	return entities.DutyTemplateData{
		DateLabel:   event.DateLabel,
		Assignments: assignments,
	}
}

func dutyTemplateFromToday(today *common.DutyTodayResult) entities.DutyTemplateData {
	if today == nil {
		return entities.DutyTemplateData{}
	}
	assignments := make([]events.DutyReminderAssignment, 0, len(today.Assignments))
	for _, a := range today.Assignments {
		if a == nil || a.Member == nil {
			continue
		}
		username := ""
		if a.Member.TelegramUsername != nil {
			username = *a.Member.TelegramUsername
		}
		assignments = append(assignments, events.DutyReminderAssignment{
			MemberID:         a.Member.ID,
			DisplayName:      a.Member.DisplayName,
			TelegramUsername: username,
			Role:             a.Role,
		})
	}
	label := today.Date
	if parsed, err := time.Parse("2006-01-02", today.Date); err == nil {
		label = parsed.Format("02.01.2006")
	}
	return dutyTemplateFromEvent(events.DutyReminderRequested{
		DateLabel:   label,
		Assignments: assignments,
	})
}
