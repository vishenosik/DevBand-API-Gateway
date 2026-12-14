package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func ServicesFromSnapshot(items []*common.DashboardServiceResult) []Service {
	out := make([]Service, len(items))
	for i, item := range items {
		out[i] = ServiceFromSnapshot(item)
	}
	return out
}

func ServiceFromSnapshot(item *common.DashboardServiceResult) Service {
	svc := item.Service
	var desc *string
	if svc.Description != "" {
		desc = &svc.Description
	}

	hosts := make([]Host, len(item.Hosts))
	for i, h := range item.Hosts {
		hosts[i] = Host{
			ID:        h.ID.String(),
			Value:     h.Value,
			Enabled:   h.Enabled,
			SortOrder: h.SortOrder,
		}
	}

	endpoints := make([]Endpoint, len(item.Endpoints))
	for i, e := range item.Endpoints {
		endpoints[i] = Endpoint{
			ID:                      e.ID.String(),
			Name:                    e.Name,
			Path:                    e.Path,
			Enabled:                 e.Enabled,
			ExpectedHTTPStatusCodes: e.ExpectedHTTPStatusCodes,
		}
	}

	var state *ServiceState
	if item.State != nil {
		state = serviceStateFromResult(item.State)
	}

	return Service{
		ID:                 svc.ID.String(),
		Name:               svc.Name,
		Description:        desc,
		Enabled:            svc.Enabled,
		PingTimeoutMs:      svc.PingTimeoutMs,
		PollIntervalSec:    svc.PollIntervalSec,
		GroupID:            uuidPtrToStringPtr(svc.GroupID),
		AlertsMuted:        svc.AlertsMuted,
		AlertsMutedUntil:   formatTimePtr(svc.AlertsMutedUntil),
		AlertAfterFailures: svc.AlertAfterFailures,
		CreatedAt:          formatTime(svc.CreatedAt),
		UpdatedAt:          formatTime(svc.UpdatedAt),
		Hosts:              hosts,
		Endpoints:          endpoints,
		State:              state,
	}
}

func serviceStateFromResult(s *common.ServiceStateResult) *ServiceState {
	return &ServiceState{
		Status:              toWireStatus(s.Status),
		LastCheckAt:         formatTimePtr(new(s.LastCheckAt)),
		LastSuccessAt:       formatTimePtr(new(s.LastSuccessAt)),
		LastFailureAt:       formatTimePtr(new(s.LastFailureAt)),
		ActiveHostID:        uuidPtrToStringPtr(new(s.ActiveHostID)),
		ActiveEndpointID:    uuidPtrToStringPtr(new(s.ActiveEndpointID)),
		ConsecutiveFailures: s.ConsecutiveFailures,
		UpdatedAt:           formatTime(s.UpdatedAt),
	}
}

func toWireStatus(status entities.ServiceStatus) string {
	switch status {
	case entities.ServiceStatusHealthy:
		return "HEALTHY"
	case entities.ServiceStatusDegraded:
		return "DEGRADED"
	case entities.ServiceStatusDown:
		return "DOWN"
	default:
		return "UNKNOWN"
	}
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func formatTimePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	s := formatTime(*t)
	return &s
}

func uuidPtrToStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}
