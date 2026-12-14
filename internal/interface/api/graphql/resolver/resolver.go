package resolver

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
)

type Resolver struct {
	ServiceUC    interfaces.ServiceUseCase
	GroupUC      interfaces.GroupUseCase
	MonitoringUC interfaces.MonitoringQueryUseCase
	DutyUC       interfaces.DutyUseCase
	WikiUC       interfaces.WikiUseCase
}

func New(
	serviceUC interfaces.ServiceUseCase,
	groupUC interfaces.GroupUseCase,
	monitoringUC interfaces.MonitoringQueryUseCase,
	dutyUC interfaces.DutyUseCase,
	wikiUC interfaces.WikiUseCase,
) *Resolver {
	return &Resolver{
		ServiceUC:    serviceUC,
		GroupUC:      groupUC,
		MonitoringUC: monitoringUC,
		DutyUC:       dutyUC,
		WikiUC:       wikiUC,
	}
}
