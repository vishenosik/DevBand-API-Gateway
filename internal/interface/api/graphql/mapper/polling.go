package gqlmapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func ServiceState(s *common.ServiceStateResult) *generated.ServiceState {
	if s == nil {
		return nil
	}
	return &generated.ServiceState{
		ServiceID:           s.ServiceID.String(),
		Status:              toGraphQLServiceStatus(s.Status),
		LastCheckAt:         new(s.LastCheckAt),
		LastSuccessAt:       new(s.LastSuccessAt),
		LastFailureAt:       new(s.LastFailureAt),
		ActiveHostID:        uuidPtrToStringPtr(new(s.ActiveHostID)),
		ActiveEndpointID:    uuidPtrToStringPtr(new(s.ActiveEndpointID)),
		ConsecutiveFailures: int(s.ConsecutiveFailures),
		UpdatedAt:           s.UpdatedAt,
	}
}

func CheckResult(r *common.CheckResultItem) *generated.CheckResult {
	if r == nil {
		return nil
	}
	return &generated.CheckResult{
		ID:             r.ID.String(),
		ServiceID:      r.ServiceID.String(),
		HostID:         r.HostID.String(),
		EndpointID:     r.EndpointID.String(),
		CheckRunID:     r.CheckRunID.String(),
		URL:            r.URL,
		Status:         toGraphQLCheckStatus(r.Status),
		HTTPStatusCode: intPtrFromInt32Ptr(r.HTTPStatusCode),
		LatencyMs:      intPtrFromInt32Ptr(r.LatencyMs),
		ErrorMessage:   r.ErrorMessage,
		CheckedAt:      r.CheckedAt,
	}
}
