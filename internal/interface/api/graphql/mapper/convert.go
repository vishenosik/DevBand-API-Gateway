package gqlmapper

import (
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func toGraphQLServiceStatus(status entities.ServiceStatus) generated.ServiceStatus {
	switch status {
	case entities.ServiceStatusHealthy:
		return generated.ServiceStatusHealthy
	case entities.ServiceStatusDegraded:
		return generated.ServiceStatusDegraded
	case entities.ServiceStatusDown:
		return generated.ServiceStatusDown
	default:
		return generated.ServiceStatusUnknown
	}
}

func toGraphQLCheckStatus(status entities.CheckStatus) generated.CheckStatus {
	switch status {
	case entities.CheckStatusOK:
		return generated.CheckStatusOk
	case entities.CheckStatusTimeout:
		return generated.CheckStatusTimeout
	default:
		return generated.CheckStatusError
	}
}

func uuidPtrToStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func BoolOrDefault(v *bool, fallback bool) bool {
	if v == nil {
		return fallback
	}
	return *v
}

func IntOrDefault(v *int, fallback int32) int32 {
	if v == nil {
		return fallback
	}
	return int32(*v)
}

func intsFromInt32s(codes []int32) []int {
	out := make([]int, len(codes))
	for i, code := range codes {
		out[i] = int(code)
	}
	return out
}

func intsToInt32sOrDefault(codes []int, fallback int32) []int32 {
	if len(codes) == 0 {
		return []int32{fallback}
	}
	out := make([]int32, len(codes))
	for i, code := range codes {
		out[i] = int32(code)
	}
	return out
}

func Int32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	return new(int32(*v))
}

func StringOrDefault(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func intPtrFromInt32Ptr(v *int32) *int {
	if v == nil {
		return nil
	}
	x := int(*v)
	return &x
}

func optionalUUID(raw *string) (uuid.UUID, bool, error) {
	if raw == nil || *raw == "" {
		return uuid.UUID{}, false, nil
	}
	parsed, err := ParseID(*raw)
	if err != nil {
		return uuid.UUID{}, false, err
	}
	return parsed, true, nil
}

func uuidPtr(id uuid.UUID, present bool) *uuid.UUID {
	if !present {
		return nil
	}
	return &id
}
