package mapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func ServiceStateFromEntity(s *entities.ServiceState) *common.ServiceStateResult {
	if s == nil {
		return nil
	}
	return &common.ServiceStateResult{
		ServiceID:           s.ServiceID,
		Status:              s.Status,
		LastCheckAt:         s.LastCheckAt,
		LastSuccessAt:       s.LastSuccessAt,
		LastFailureAt:       s.LastFailureAt,
		ActiveHostID:        s.ActiveHostID,
		ActiveEndpointID:    s.ActiveEndpointID,
		ConsecutiveFailures: s.ConsecutiveFailures,
		UpdatedAt:           s.UpdatedAt,
	}
}

func CheckResultFromEntity(r *entities.CheckResult) *common.CheckResultItem {
	if r == nil {
		return nil
	}
	return &common.CheckResultItem{
		ID:             r.ID,
		ServiceID:      r.ServiceID,
		HostID:         r.HostID,
		EndpointID:     r.EndpointID,
		CheckRunID:     r.CheckRunID,
		URL:            r.URL,
		Status:         r.Status,
		HTTPStatusCode: r.HTTPStatusCode,
		LatencyMs:      new(int32(r.Latency.Milliseconds())),
		ErrorMessage:   r.ErrorMessage,
		CheckedAt:      r.CheckedAt,
	}
}
