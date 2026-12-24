package health

import (
	"context"
	"sync"
	"time"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

const healthCheckPingTimeout = 2 * time.Second

type service struct {
	pingers []repositories.Pinger
}

func New(pingers ...repositories.Pinger) interfaces.HealthUseCase {
	return &service{
		pingers: pingers,
	}
}

func (s *service) Check(ctx context.Context) (*entities.HealthCheck, error) {
	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)

	subsystems := make([]entities.SubsystemHealth, 0, len(s.pingers))

	for _, pinger := range s.pingers {
		if pinger == nil {
			continue
		}

		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, healthCheckPingTimeout)
			defer cancel()

			healthy := pinger.Ping(ctx) == nil

			mu.Lock()
			subsystems = append(subsystems, entities.SubsystemHealth{
				Name:    pinger.Name(),
				Healthy: healthy,
			})
			mu.Unlock()
		})
	}

	wg.Wait()

	return &entities.HealthCheck{
		Subsystems: subsystems,
	}, nil
}
