package gqlmapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func AvailabilityBucket(b *common.AvailabilityBucketResult) *generated.AvailabilityBucket {
	if b == nil {
		return nil
	}
	return &generated.AvailabilityBucket{
		StartedAt:    b.StartedAt,
		EndedAt:      b.EndedAt,
		Status:       toGraphQLServiceStatus(b.Status),
		RunCount:     int(b.RunCount),
		HealthyCount: int(b.HealthyCount),
		LatencyMsAvg: intPtrFromInt32Ptr(b.LatencyMsAvg),
		LatencyMsMax: intPtrFromInt32Ptr(b.LatencyMsMax),
	}
}

func AvailabilityBuckets(items []*common.AvailabilityBucketResult) []*generated.AvailabilityBucket {
	out := make([]*generated.AvailabilityBucket, len(items))
	for i, item := range items {
		out[i] = AvailabilityBucket(item)
	}
	return out
}

func ServiceAvailability(r *common.ServiceAvailabilityResult) *generated.ServiceAvailability {
	if r == nil {
		return nil
	}
	return &generated.ServiceAvailability{
		ServiceID:     r.ServiceID.String(),
		From:          r.From,
		To:            r.To,
		BucketSec:     int(r.BucketSec),
		UptimePercent: r.UptimePercent,
		Buckets:       AvailabilityBuckets(r.Buckets),
	}
}

func ServicesAvailability(items []*common.ServiceAvailabilityResult) []*generated.ServiceAvailability {
	out := make([]*generated.ServiceAvailability, len(items))
	for i, item := range items {
		out[i] = ServiceAvailability(item)
	}
	return out
}
