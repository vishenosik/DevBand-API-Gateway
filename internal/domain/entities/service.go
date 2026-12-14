package entities

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const defaultAlertAfterFailures int32 = 1

type Service struct {
	base
	name               string
	description        string
	enabled            bool
	pingTimeout        time.Duration
	pollInterval       time.Duration
	groupID            *uuid.UUID
	alertsMuted        bool
	alertsMutedUntil   *time.Time
	alertAfterFailures int32
}

func NewService(variants ServiceVariants, opts ...func(*Service)) *Service {
	s := &Service{
		base:               newBase(),
		name:               variants.Name,
		description:        variants.Description,
		enabled:            variants.Enabled,
		pingTimeout:        variants.PingTimeout,
		pollInterval:       variants.PollInterval,
		groupID:            cloneUUIDPtr(variants.GroupID),
		alertsMuted:        variants.AlertsMuted,
		alertsMutedUntil:   cloneTimePtr(variants.AlertsMutedUntil),
		alertAfterFailures: resolveAlertAfterFailures(variants.AlertAfterFailures),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func Created(variants Base) func(*Service) {
	return func(s *Service) {
		s.base = newBase(created(variants))
	}
}

func (s *Service) Name() string { return s.name }

func (s *Service) Description() string { return s.description }

func (s *Service) Enabled() bool { return s.enabled }

func (s *Service) PingTimeout() time.Duration { return s.pingTimeout }

func (s *Service) PollInterval() time.Duration { return s.pollInterval }

func (s *Service) GroupID() *uuid.UUID { return cloneUUIDPtr(s.groupID) }

func (s *Service) AlertsMuted() bool { return s.alertsMuted }

func (s *Service) AlertsMutedUntil() *time.Time { return cloneTimePtr(s.alertsMutedUntil) }

func (s *Service) AlertAfterFailures() int32 { return s.alertAfterFailures }

func (s *Service) AlertsMutedAt(now time.Time) bool {
	if s.alertsMuted {
		return true
	}
	if s.alertsMutedUntil != nil && now.Before(*s.alertsMutedUntil) {
		return true
	}
	return false
}

func (s *Service) Update(variants ServiceVariants) error {
	s.name = variants.Name
	s.description = variants.Description
	s.enabled = variants.Enabled
	s.pingTimeout = variants.PingTimeout
	s.pollInterval = variants.PollInterval
	s.groupID = cloneUUIDPtr(variants.GroupID)
	s.alertsMuted = variants.AlertsMuted
	s.alertsMutedUntil = cloneTimePtr(variants.AlertsMutedUntil)
	s.alertAfterFailures = resolveAlertAfterFailures(variants.AlertAfterFailures)

	s.update()
	return s.validate()
}

type ValidatedService = *Validated[*Service]

type ServiceVariants struct {
	Name               string
	Description        string
	Enabled            bool
	PingTimeout        time.Duration
	PollInterval       time.Duration
	GroupID            *uuid.UUID
	AlertsMuted        bool
	AlertsMutedUntil   *time.Time
	AlertAfterFailures int32
}

func (s Service) validate() error {
	var err *multierror.Error

	if strings.TrimSpace(s.name) == "" {
		err = multierror.Append(err, xerrors.InvalidNameError("Service", s.name))
	}
	if s.pingTimeout <= 0 {
		err = multierror.Append(err, xerrors.PingTimeoutInvalidError())
	}
	if s.pollInterval <= 0 {
		err = multierror.Append(err, xerrors.PollIntervalInvalidError())
	}
	if s.groupID != nil && *s.groupID == uuid.Nil {
		err = multierror.Append(err, xerrors.InvalidIDError())
	}
	if s.alertAfterFailures < 1 {
		err = multierror.Append(err, xerrors.AlertAfterFailuresInvalidError())
	}

	if er := s.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}

func resolveAlertAfterFailures(n int32) int32 {
	if n <= 0 {
		return defaultAlertAfterFailures
	}
	return n
}

func cloneUUIDPtr(id *uuid.UUID) *uuid.UUID {
	if id == nil {
		return nil
	}
	cp := *id
	return &cp
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	cp := t.UTC()
	return &cp
}
