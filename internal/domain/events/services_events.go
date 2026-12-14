package events

import (
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type ServiceStateUpdated struct {
	base
	serviceID uuid.UUID
}

func NewServiceStateUpdated(serviceID uuid.UUID) ServiceStateUpdated {
	return ServiceStateUpdated{
		base:      newBase(serviceID),
		serviceID: serviceID,
	}
}

func (e ServiceStateUpdated) EventName() string { return "service.state.updated" }

func (e ServiceStateUpdated) ServiceID() uuid.UUID { return e.serviceID }

type ServiceStatusChanged struct {
	base
	ServiceID      uuid.UUID
	ServiceName    string
	Status         entities.ServiceStatus
	PreviousStatus entities.ServiceStatus
	Severity       string
	FailedProbes   []string
	ActiveProbe    string
}

func NewServiceStatusChanged(
	serviceID uuid.UUID,
	serviceName string,
	status entities.ServiceStatus,
	previousStatus entities.ServiceStatus,
	severity string,
	failedProbes []string,
	activeProbe string,
) ServiceStatusChanged {
	return ServiceStatusChanged{
		base:           newBase(serviceID),
		ServiceID:      serviceID,
		ServiceName:    serviceName,
		Status:         status,
		PreviousStatus: previousStatus,
		Severity:       severity,
		FailedProbes:   failedProbes,
		ActiveProbe:    activeProbe,
	}
}

func (e ServiceStatusChanged) EventName() string { return "service.status.changed" }

type ServiceUpdated struct {
	base
	serviceID uuid.UUID
}

func NewServiceUpdated(serviceID uuid.UUID) ServiceUpdated {
	return ServiceUpdated{
		base:      newBase(serviceID),
		serviceID: serviceID,
	}
}

func (e ServiceUpdated) EventName() string { return "service.updated" }

func (e ServiceUpdated) ServiceID() uuid.UUID { return e.serviceID }

type AlertKind string

const (
	AlertKindIncident AlertKind = "incident"
	AlertKindRecovery AlertKind = "recovery"
)

type ServiceAlert struct {
	base
	ServiceID           uuid.UUID
	ServiceName         string
	Status              entities.ServiceStatus
	PreviousStatus      entities.ServiceStatus
	Severity            string
	FailedProbes        []string
	ActiveProbe         string
	ConsecutiveFailures int32
	Kind                AlertKind
}

func NewServiceAlert(
	serviceID uuid.UUID,
	serviceName string,
	status entities.ServiceStatus,
	previousStatus entities.ServiceStatus,
	severity string,
	failedProbes []string,
	activeProbe string,
	consecutiveFailures int32,
	kind AlertKind,
) ServiceAlert {
	return ServiceAlert{
		base:                newBase(serviceID),
		ServiceID:           serviceID,
		ServiceName:         serviceName,
		Status:              status,
		PreviousStatus:      previousStatus,
		Severity:            severity,
		FailedProbes:        append([]string(nil), failedProbes...),
		ActiveProbe:         activeProbe,
		ConsecutiveFailures: consecutiveFailures,
		Kind:                kind,
	}
}

func (e ServiceAlert) EventName() string { return "service.alert" }

func (e ServiceAlert) IsRecovery() bool { return e.Kind == AlertKindRecovery }
