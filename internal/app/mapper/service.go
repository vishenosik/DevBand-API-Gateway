package mapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func ServiceFromEntity(s *entities.Service) *common.ServiceResult {
	if s == nil {
		return nil
	}
	return &common.ServiceResult{
		ID:                 s.ID(),
		Name:               s.Name(),
		Description:        s.Description(),
		Enabled:            s.Enabled(),
		PingTimeoutMs:      int32(s.PingTimeout().Milliseconds()),
		PollIntervalSec:    int32(s.PollInterval().Seconds()),
		GroupID:            s.GroupID(),
		AlertsMuted:        s.AlertsMuted(),
		AlertsMutedUntil:   s.AlertsMutedUntil(),
		AlertAfterFailures: s.AlertAfterFailures(),
		CreatedAt:          s.CreatedAt(),
		UpdatedAt:          s.UpdatedAt(),
	}
}

func HostFromEntity(h *entities.Host) *common.HostResult {
	if h == nil {
		return nil
	}
	return &common.HostResult{
		ID:        h.ID(),
		ServiceID: h.ServiceID(),
		Value:     h.Value(),
		SortOrder: h.SortOrder(),
		Enabled:   h.Enabled(),
		CreatedAt: h.CreatedAt(),
		UpdatedAt: h.UpdatedAt(),
	}
}

func EndpointFromEntity(e *entities.Endpoint) *common.EndpointResult {
	if e == nil {
		return nil
	}
	return &common.EndpointResult{
		ID:                      e.ID(),
		ServiceID:               e.ServiceID(),
		Name:                    e.Name(),
		Path:                    e.Path(),
		Enabled:                 e.Enabled(),
		ExpectedHTTPStatusCodes: e.ExpectedHTTPStatusCodes(),
		CreatedAt:               e.CreatedAt(),
		UpdatedAt:               e.UpdatedAt(),
	}
}

func GroupFromEntity(g *entities.Group) *common.GroupResult {
	if g == nil {
		return nil
	}
	return &common.GroupResult{
		ID:          g.ID(),
		Name:        g.Name(),
		Description: g.Description(),
		CreatedAt:   g.CreatedAt(),
		UpdatedAt:   g.UpdatedAt(),
	}
}
