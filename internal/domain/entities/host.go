package entities

import (
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type Host struct {
	base
	serviceID uuid.UUID
	value     string
	sortOrder int32
	enabled   bool
}

func NewHost(variants HostVariants, opts ...func(*Host)) *Host {
	h := &Host{
		base:      newBase(),
		serviceID: variants.ServiceID,
		value:     variants.Value,
		sortOrder: variants.SortOrder,
		enabled:   variants.Enabled,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

func CreatedHost(variants Base) func(*Host) {
	return func(h *Host) {
		h.base = newBase(created(variants))
	}
}

func (h *Host) ServiceID() uuid.UUID { return h.serviceID }

func (h *Host) Value() string { return h.value }

func (h *Host) SortOrder() int32 { return h.sortOrder }

func (h *Host) Enabled() bool { return h.enabled }

func (h *Host) Update(variants HostVariants) error {
	h.serviceID = variants.ServiceID
	h.value = variants.Value
	h.sortOrder = variants.SortOrder
	h.enabled = variants.Enabled

	h.update()
	return h.validate()
}

type ValidatedHost = *Validated[*Host]

type HostVariants struct {
	ServiceID uuid.UUID
	Value     string
	SortOrder int32
	Enabled   bool
}

func (h Host) validate() error {
	var err *multierror.Error

	if h.serviceID == uuid.Nil {
		err = multierror.Append(err, xerrors.InvalidIDError())
	}
	if strings.TrimSpace(h.value) == "" {
		err = multierror.Append(err, xerrors.HostValueRequiredError())
	}

	if er := h.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}
