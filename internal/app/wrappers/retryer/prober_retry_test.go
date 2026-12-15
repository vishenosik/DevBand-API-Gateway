package retryer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type sequenceProber struct {
	responses []repositories.ProbeResponse
	calls     int
}

func (p *sequenceProber) Probe(_ context.Context, _ repositories.ProbeRequest) repositories.ProbeResponse {
	i := p.calls
	p.calls++
	if i >= len(p.responses) {
		return p.responses[len(p.responses)-1]
	}
	return p.responses[i]
}

func TestProberRetryReturnsOKWithoutExtraAttempts(t *testing.T) {
	t.Parallel()

	stub := &sequenceProber{
		responses: []repositories.ProbeResponse{
			{Status: entities.CheckStatusOK},
		},
	}
	probe := NewProberRetry(stub)

	got := probe.Probe(context.Background(), repositories.ProbeRequest{URL: "https://example/health"})
	require.Equal(t, entities.CheckStatusOK, got.Status)
	require.Equal(t, 1, stub.calls)
}
