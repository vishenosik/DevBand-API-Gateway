package entities

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const (
	defaultHolidayName    = "Праздник"
	maxDutyDisplayNameLen = 255
)

var telegramUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{5,32}$`)

type DutyMemberRole string

const (
	DutyMemberRoleDev DutyMemberRole = "dev"
	DutyMemberRoleQA  DutyMemberRole = "qa"
)

func (r DutyMemberRole) valid() bool {
	switch r {
	case DutyMemberRoleDev, DutyMemberRoleQA:
		return true
	default:
		return false
	}
}

type DutyEntryKind string

const (
	DutyEntryKindDuty     DutyEntryKind = "duty"
	DutyEntryKindVacation DutyEntryKind = "vacation"
)

func (k DutyEntryKind) valid() bool {
	switch k {
	case DutyEntryKindDuty, DutyEntryKindVacation:
		return true
	default:
		return false
	}
}

type DutyTemplateAssignment struct {
	RoleLabel       string
	TelegramMention string
	DisplayName     string
}

type DutyTemplateData struct {
	DateLabel   string
	Assignments []DutyTemplateAssignment
}

type DutyMember struct {
	base
	displayName      string
	telegramUsername string
	role             DutyMemberRole
	enabled          bool
}

type DutyMemberVariants struct {
	DisplayName      string
	TelegramUsername string
	Role             DutyMemberRole
	Enabled          bool
}

func NewDutyMember(variants DutyMemberVariants, opts ...func(*DutyMember)) *DutyMember {
	m := &DutyMember{
		base:             newBase(),
		displayName:      strings.TrimSpace(variants.DisplayName),
		telegramUsername: normalizeTelegramUsername(variants.TelegramUsername),
		role:             variants.Role,
		enabled:          variants.Enabled,
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

func CreatedDutyMember(variants Base) func(*DutyMember) {
	return func(m *DutyMember) {
		m.base = newBase(created(variants))
	}
}

func (m *DutyMember) DisplayName() string { return m.displayName }

func (m *DutyMember) TelegramUsername() string { return m.telegramUsername }

func (m *DutyMember) Role() DutyMemberRole { return m.role }

func (m *DutyMember) Enabled() bool { return m.enabled }

func (m *DutyMember) Update(variants DutyMemberVariants) error {
	m.displayName = strings.TrimSpace(variants.DisplayName)
	m.telegramUsername = normalizeTelegramUsername(variants.TelegramUsername)
	m.role = variants.Role
	m.enabled = variants.Enabled
	m.update()
	return m.validate()
}

type ValidatedDutyMember = *Validated[*DutyMember]

func (m DutyMember) validate() error {
	var err *multierror.Error

	if m.displayName == "" {
		err = multierror.Append(err, xerrors.DutyDisplayNameRequiredError())
	}
	if utf8.RuneCountInString(m.displayName) > maxDutyDisplayNameLen {
		err = multierror.Append(err, xerrors.DutyDisplayNameTooLongError())
	}
	if m.telegramUsername != "" && !telegramUsernamePattern.MatchString(m.telegramUsername) {
		err = multierror.Append(err, xerrors.DutyTelegramUsernameInvalidError())
	}
	if !m.role.valid() {
		err = multierror.Append(err, xerrors.DutyMemberRoleInvalidError())
	}

	if er := m.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}

func normalizeTelegramUsername(raw string) string {
	s := strings.TrimSpace(raw)
	return strings.TrimPrefix(s, "@")
}

type DutyEntry struct {
	base
	memberID uuid.UUID
	date     time.Time
	kind     DutyEntryKind
}

type DutyEntryVariants struct {
	MemberID uuid.UUID
	Date     time.Time
	Kind     DutyEntryKind
}

func NewDutyEntry(variants DutyEntryVariants, opts ...func(*DutyEntry)) *DutyEntry {
	e := &DutyEntry{
		base:     newBase(),
		memberID: variants.MemberID,
		date:     civilDateUTC(variants.Date),
		kind:     variants.Kind,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

func CreatedDutyEntry(variants Base) func(*DutyEntry) {
	return func(e *DutyEntry) {
		e.base = newBase(created(variants))
	}
}

func (e *DutyEntry) MemberID() uuid.UUID { return e.memberID }

func (e *DutyEntry) Date() time.Time { return e.date }

func (e *DutyEntry) Kind() DutyEntryKind { return e.kind }

type ValidatedDutyEntry = *Validated[*DutyEntry]

func (e DutyEntry) validate() error {
	var err *multierror.Error

	if e.memberID == uuid.Nil {
		err = multierror.Append(err, xerrors.DutyMemberIDRequiredError())
	}
	if e.date.IsZero() {
		err = multierror.Append(err, xerrors.DutyDateRequiredError())
	}
	if !e.kind.valid() {
		err = multierror.Append(err, xerrors.DutyEntryKindInvalidError())
	}

	if er := e.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}

type DutyHoliday struct {
	date      time.Time
	name      string
	createdAt time.Time
	updatedAt time.Time
}

type DutyHolidayVariants struct {
	Date      time.Time
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewDutyHoliday(variants DutyHolidayVariants, opts ...func(*DutyHoliday)) *DutyHoliday {
	now := time.Now().UTC()
	name := strings.TrimSpace(variants.Name)
	if name == "" {
		name = defaultHolidayName
	}
	h := &DutyHoliday{
		date:      civilDateUTC(variants.Date),
		name:      name,
		createdAt: now,
		updatedAt: now,
	}
	if !variants.CreatedAt.IsZero() {
		h.createdAt = variants.CreatedAt
	}
	if !variants.UpdatedAt.IsZero() {
		h.updatedAt = variants.UpdatedAt
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

func CreatedDutyHoliday(createdAt, updatedAt time.Time) func(*DutyHoliday) {
	return func(h *DutyHoliday) {
		h.createdAt = createdAt
		h.updatedAt = updatedAt
	}
}

func (h *DutyHoliday) Date() time.Time { return h.date }

func (h *DutyHoliday) Name() string { return h.name }

func (h *DutyHoliday) CreatedAt() time.Time { return h.createdAt }

func (h *DutyHoliday) UpdatedAt() time.Time { return h.updatedAt }

type ValidatedDutyHoliday = *Validated[*DutyHoliday]

func (h DutyHoliday) validate() error {
	var err *multierror.Error

	if h.date.IsZero() {
		err = multierror.Append(err, xerrors.DutyHolidayDateRequiredError())
	}
	if strings.TrimSpace(h.name) == "" {
		err = multierror.Append(err, xerrors.DutyHolidayNameRequiredError())
	}
	if utf8.RuneCountInString(h.name) > maxDutyDisplayNameLen {
		err = multierror.Append(err, xerrors.DutyHolidayNameTooLongError())
	}
	if h.createdAt.IsZero() || h.updatedAt.IsZero() {
		err = multierror.Append(err, xerrors.DutyHolidayTimestampsRequiredError())
	}
	if h.createdAt.After(h.updatedAt) {
		err = multierror.Append(err, xerrors.DutyHolidayCreatedAfterUpdatedError())
	}

	return err.ErrorOrNil()
}

func civilDateUTC(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
