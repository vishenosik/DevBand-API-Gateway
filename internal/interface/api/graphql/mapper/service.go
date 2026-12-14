package gqlmapper

import (
	"fmt"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func Service(s *common.ServiceResult) *generated.Service {
	if s == nil {
		return nil
	}
	var desc *string
	if s.Description != "" {
		desc = &s.Description
	}
	return &generated.Service{
		ID:                 s.ID.String(),
		Name:               new(s.Name),
		Description:        desc,
		Enabled:            new(s.Enabled),
		PingTimeoutMs:      new(int(s.PingTimeoutMs)),
		PollIntervalSec:    new(int(s.PollIntervalSec)),
		GroupID:            uuidPtrToStringPtr(s.GroupID),
		AlertsMuted:        new(s.AlertsMuted),
		AlertsMutedUntil:   s.AlertsMutedUntil,
		AlertAfterFailures: new(int(s.AlertAfterFailures)),
		CreatedAt:          new(s.CreatedAt),
		UpdatedAt:          new(s.UpdatedAt),
	}
}

func Host(h *common.HostResult) *generated.Host {
	if h == nil {
		return nil
	}
	return &generated.Host{
		ID:        h.ID.String(),
		ServiceID: h.ServiceID.String(),
		Value:     new(h.Value),
		SortOrder: new(int(h.SortOrder)),
		Enabled:   new(h.Enabled),
		CreatedAt: new(h.CreatedAt),
		UpdatedAt: new(h.UpdatedAt),
	}
}

func Hosts(items []*common.HostResult) []*generated.Host {
	out := make([]*generated.Host, len(items))
	for i, item := range items {
		out[i] = Host(item)
	}
	return out
}

func Endpoint(e *common.EndpointResult) *generated.Endpoint {
	if e == nil {
		return nil
	}
	return &generated.Endpoint{
		ID:                      e.ID.String(),
		ServiceID:               e.ServiceID.String(),
		Name:                    new(e.Name),
		Path:                    new(e.Path),
		Enabled:                 new(e.Enabled),
		ExpectedHTTPStatusCodes: intsFromInt32s(e.ExpectedHTTPStatusCodes),
		CreatedAt:               new(e.CreatedAt),
		UpdatedAt:               new(e.UpdatedAt),
	}
}

func Endpoints(items []*common.EndpointResult) []*generated.Endpoint {
	out := make([]*generated.Endpoint, len(items))
	for i, item := range items {
		out[i] = Endpoint(item)
	}
	return out
}

func ParseID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%w: %w", xerrors.InvalidIDError(), err)
	}
	return parsed, nil
}

func ServiceHostInputs(items []*generated.ServiceHostInput) ([]command.ServiceHostInput, error) {
	if items == nil {
		return nil, nil
	}
	out := make([]command.ServiceHostInput, len(items))
	for i, item := range items {
		if item == nil || item.Value == nil {
			return nil, xerrors.HostValueRequiredError()
		}
		id, present, err := optionalUUID(item.ID)
		if err != nil {
			return nil, err
		}
		out[i] = command.ServiceHostInput{
			ID:        uuidPtr(id, present),
			Value:     *item.Value,
			SortOrder: IntOrDefault(item.SortOrder, 0),
			Enabled:   BoolOrDefault(item.Enabled, true),
		}
	}
	return out, nil
}

func ServiceEndpointInputs(items []*generated.ServiceEndpointInput) ([]command.ServiceEndpointInput, error) {
	if items == nil {
		return nil, nil
	}
	out := make([]command.ServiceEndpointInput, len(items))
	for i, item := range items {
		if item == nil || item.Name == nil {
			return nil, xerrors.InvalidNameError("Endpoint", "")
		}
		if item.Path == nil {
			return nil, xerrors.PathRequiredError()
		}
		id, present, err := optionalUUID(item.ID)
		if err != nil {
			return nil, err
		}
		out[i] = command.ServiceEndpointInput{
			ID:                      uuidPtr(id, present),
			Name:                    *item.Name,
			Path:                    *item.Path,
			Enabled:                 BoolOrDefault(item.Enabled, true),
			ExpectedHTTPStatusCodes: intsToInt32sOrDefault(item.ExpectedHTTPStatusCodes, 200),
		}
	}
	return out, nil
}

func ServiceGroup(g *common.GroupResult) *generated.ServiceGroup {
	if g == nil {
		return nil
	}
	var desc *string
	if g.Description != "" {
		desc = &g.Description
	}
	return &generated.ServiceGroup{
		ID:          g.ID.String(),
		Name:        g.Name,
		Description: desc,
		CreatedAt:   new(g.CreatedAt),
		UpdatedAt:   new(g.UpdatedAt),
	}
}

func OptionalCreateGroupID(raw *string) (*uuid.UUID, error) {
	id, present, err := optionalUUID(raw)
	if err != nil {
		return nil, err
	}
	return uuidPtr(id, present), nil
}

func OptionalUpdateGroupID(raw graphql.Omittable[*string]) (command.OptionalGroupID, error) {
	if !raw.IsSet() {
		return command.OptionalGroupID{}, nil
	}
	value := raw.Value()
	if value == nil || *value == "" {
		return command.OptionalGroupID{Set: true, Value: nil}, nil
	}
	id, err := ParseID(*value)
	if err != nil {
		return command.OptionalGroupID{}, err
	}
	return command.OptionalGroupID{Set: true, Value: &id}, nil
}

func OptionalUpdateTime(raw graphql.Omittable[*time.Time]) command.OptionalTime {
	if !raw.IsSet() {
		return command.OptionalTime{}
	}
	value := raw.Value()
	if value == nil {
		return command.OptionalTime{Set: true, Value: nil}
	}
	cp := value.UTC()
	return command.OptionalTime{Set: true, Value: &cp}
}
