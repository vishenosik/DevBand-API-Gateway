package retryer

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/sethvargo/go-retry"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type ProberRetry struct {
	repositories.Prober
}

func NewProberRetry(prober repositories.Prober) *ProberRetry {
	return &ProberRetry{
		Prober: prober,
	}
}

func (r *ProberRetry) Probe(ctx context.Context, req repositories.ProbeRequest) repositories.ProbeResponse {
	var resp repositories.ProbeResponse

	retryer := retry.NewFibonacci(time.Second * 5)
	retryer = retry.WithMaxRetries(3, retryer)

	err := retry.Do(ctx, retryer, func(ctx context.Context) (err error) {
		slog.Debug("probing", "url", req.URL)
		resp = r.Prober.Probe(ctx, req)
		if resp.Status == entities.CheckStatusOK {
			return nil
		}
		slog.Info("probe failed", logs.Error(errors.New(*resp.ErrorMessage)))
		return retry.RetryableError(errors.New("probe failed"))
	})
	if err != nil {
		slog.Error("probe failed", logs.Error(err))
	}

	return resp
}
