package entities

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type TemplateData struct {
	EventID             string
	ServiceID           string
	ServiceName         string
	Status              string
	PreviousStatus      string
	Severity            string
	FailedProbes        []string
	ActiveProbe         string
	CheckedAt           time.Time
	ConsecutiveFailures int32
	IsRecovery          bool
	IsDown              bool
	FailedProbesList    string
}

type TelegramChatType string

const (
	TelegramChatTypePrivate    TelegramChatType = "private"
	TelegramChatTypeGroup      TelegramChatType = "group"
	TelegramChatTypeSupergroup TelegramChatType = "supergroup"
	TelegramChatTypeChannel    TelegramChatType = "channel"
)

type TelegramTemplatePurpose string

const (
	TelegramTemplatePurposeStatusChanged TelegramTemplatePurpose = "status_changed"
	TelegramTemplatePurposeDutyReminder  TelegramTemplatePurpose = "duty_reminder"
)

type TelegramChat struct {
	base
	chatID   int64
	title    string
	chatType TelegramChatType
	username string
	enabled  bool
}

func NewTelegramChat(variants TelegramChatVariants, opts ...func(*TelegramChat)) *TelegramChat {
	c := &TelegramChat{
		base:     newBase(),
		chatID:   variants.ChatID,
		title:    strings.TrimSpace(variants.Title),
		chatType: variants.ChatType,
		username: strings.TrimSpace(variants.Username),
		enabled:  variants.Enabled,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func CreatedTelegramChat(variants Base) func(*TelegramChat) {
	return func(c *TelegramChat) {
		c.base = newBase(created(variants))
	}
}

func (c *TelegramChat) ChatID() int64 { return c.chatID }

func (c *TelegramChat) Title() string { return c.title }

func (c *TelegramChat) ChatType() TelegramChatType { return c.chatType }

func (c *TelegramChat) Username() string { return c.username }

func (c *TelegramChat) Enabled() bool { return c.enabled }

func (c *TelegramChat) Update(variants TelegramChatVariants) error {
	c.chatID = variants.ChatID
	c.title = strings.TrimSpace(variants.Title)
	c.chatType = variants.ChatType
	c.username = strings.TrimSpace(variants.Username)
	c.enabled = variants.Enabled
	c.update()
	return c.validate()
}

type ValidatedTelegramChat = *Validated[*TelegramChat]

type TelegramChatVariants struct {
	ChatID   int64
	Title    string
	ChatType TelegramChatType
	Username string
	Enabled  bool
}

func (c TelegramChat) validate() error {
	var err *multierror.Error

	if c.chatID == 0 {
		err = multierror.Append(err, xerrors.TelegramChatIDRequiredError())
	}
	if c.chatType != "" && !c.chatType.valid() {
		err = multierror.Append(err, xerrors.TelegramChatTypeInvalidError())
	}
	if utf8.RuneCountInString(c.title) > 512 {
		err = multierror.Append(err, xerrors.TelegramTitleTooLongError())
	}

	if er := c.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}

func (t TelegramChatType) valid() bool {
	switch t {
	case TelegramChatTypePrivate, TelegramChatTypeGroup, TelegramChatTypeSupergroup, TelegramChatTypeChannel:
		return true
	default:
		return false
	}
}

type TelegramTemplate struct {
	base
	purpose TelegramTemplatePurpose
	name    string
	body    string
	enabled bool
}

func NewTelegramTemplate(variants TelegramTemplateVariants, opts ...func(*TelegramTemplate)) *TelegramTemplate {
	t := &TelegramTemplate{
		base:    newBase(),
		purpose: variants.Purpose,
		name:    strings.TrimSpace(variants.Name),
		body:    variants.Body,
		enabled: variants.Enabled,
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

func CreatedTelegramTemplate(variants Base) func(*TelegramTemplate) {
	return func(t *TelegramTemplate) {
		t.base = newBase(created(variants))
	}
}

func (t *TelegramTemplate) Purpose() TelegramTemplatePurpose { return t.purpose }

func (t *TelegramTemplate) Name() string { return t.name }

func (t *TelegramTemplate) Body() string { return t.body }

func (t *TelegramTemplate) Enabled() bool { return t.enabled }

func (t *TelegramTemplate) Update(variants TelegramTemplateVariants) error {
	t.purpose = variants.Purpose
	t.name = strings.TrimSpace(variants.Name)
	t.body = variants.Body
	t.enabled = variants.Enabled
	t.update()
	return t.validate()
}

type ValidatedTelegramTemplate = *Validated[*TelegramTemplate]

type TelegramTemplateVariants struct {
	Purpose TelegramTemplatePurpose
	Name    string
	Body    string
	Enabled bool
}

func (t TelegramTemplate) validate() error {
	var err *multierror.Error

	if t.purpose != TelegramTemplatePurposeStatusChanged && t.purpose != TelegramTemplatePurposeDutyReminder {
		err = multierror.Append(err, xerrors.TelegramPurposeInvalidError())
	}
	if strings.TrimSpace(t.name) == "" {
		err = multierror.Append(err, xerrors.InvalidNameError("TelegramTemplate", t.name))
	}
	if strings.TrimSpace(t.body) == "" {
		err = multierror.Append(err, xerrors.TelegramTemplateBodyRequiredError())
	}

	if er := t.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}

type TelegramBotIdentity struct {
	ID       int64
	Username string
}
