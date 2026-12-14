package entities

import (
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const defaultExpectedHTTPStatusCode int32 = 200

type Endpoint struct {
	base
	serviceID               uuid.UUID
	name                    string
	path                    string
	enabled                 bool
	expectedHTTPStatusCodes []int32
}

func resolveExpectedHTTPStatusCodes(codes []int32) []int32 {
	if len(codes) == 0 {
		return []int32{defaultExpectedHTTPStatusCode}
	}
	seen := make(map[int32]struct{}, len(codes))
	out := make([]int32, 0, len(codes))
	for _, code := range codes {
		if code == 0 {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	if len(out) == 0 {
		return []int32{defaultExpectedHTTPStatusCode}
	}
	return out
}

func NewEndpoint(variants EndpointVariants, opts ...func(*Endpoint)) *Endpoint {
	e := &Endpoint{
		base:                    newBase(),
		serviceID:               variants.ServiceID,
		name:                    variants.Name,
		path:                    variants.Path,
		enabled:                 variants.Enabled,
		expectedHTTPStatusCodes: resolveExpectedHTTPStatusCodes(variants.ExpectedHTTPStatusCodes),
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

func CreatedEndpoint(variants Base) func(*Endpoint) {
	return func(e *Endpoint) {
		e.base = newBase(created(variants))
	}
}

func (e *Endpoint) ServiceID() uuid.UUID { return e.serviceID }

func (e *Endpoint) Name() string { return e.name }

func (e *Endpoint) Path() string { return e.path }

func (e *Endpoint) Enabled() bool { return e.enabled }

func (e *Endpoint) ExpectedHTTPStatusCodes() []int32 {
	return append([]int32(nil), e.expectedHTTPStatusCodes...)
}

func (e *Endpoint) Update(variants EndpointVariants) error {
	e.serviceID = variants.ServiceID
	e.name = variants.Name
	e.path = variants.Path
	e.enabled = variants.Enabled
	e.expectedHTTPStatusCodes = resolveExpectedHTTPStatusCodes(variants.ExpectedHTTPStatusCodes)

	e.update()
	return e.validate()
}

type ValidatedEndpoint = *Validated[*Endpoint]

type EndpointVariants struct {
	ServiceID               uuid.UUID
	Name                    string
	Path                    string
	Enabled                 bool
	ExpectedHTTPStatusCodes []int32
}

func (e Endpoint) validate() error {
	var err *multierror.Error

	if e.serviceID == uuid.Nil {
		err = multierror.Append(err, xerrors.InvalidIDError())
	}

	if strings.TrimSpace(e.name) == "" {
		err = multierror.Append(err, xerrors.InvalidNameError("Endpoint", e.name))
	}

	if strings.TrimSpace(e.path) == "" {
		err = multierror.Append(err, xerrors.PathRequiredError())
	}

	if !strings.HasPrefix(e.path, "/") {
		err = multierror.Append(err, xerrors.PathMustStartWithSlashError())
	}

	if len(e.expectedHTTPStatusCodes) == 0 {
		err = multierror.Append(err, xerrors.ExpectedHTTPStatusCodesRequiredError())
	}

	for _, code := range e.expectedHTTPStatusCodes {
		if code < 100 || code > 599 {
			err = multierror.Append(err, xerrors.ExpectedHTTPStatusCodeInvalidError(code))
		}
	}

	if er := e.base.validate(); er != nil {
		err = multierror.Append(err, er)
	}

	return err.ErrorOrNil()
}
