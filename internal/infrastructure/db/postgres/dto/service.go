package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbCreateServiceParams(service entities.ValidatedService) db.CreateServiceParams {
	s := service.Value
	return db.CreateServiceParams{
		ID:                 s.ID(),
		Name:               s.Name(),
		Description:        textFromString(s.Description()),
		Enabled:            s.Enabled(),
		PingTimeoutMs:      int32(s.PingTimeout().Milliseconds()),
		PollIntervalSec:    int32(s.PollInterval().Seconds()),
		GroupID:            pgUUIDFromUUIDPtr(s.GroupID()),
		AlertsMuted:        s.AlertsMuted(),
		AlertsMutedUntil:   timestamptzFromTimePtr(s.AlertsMutedUntil()),
		AlertAfterFailures: s.AlertAfterFailures(),
		CreatedAt:          timestamptzFromTime(s.CreatedAt()),
		UpdatedAt:          timestamptzFromTime(s.UpdatedAt()),
	}
}

func ToDbUpdateServiceParams(service entities.ValidatedService) db.UpdateServiceParams {
	s := service.Value
	return db.UpdateServiceParams{
		ID:                 s.ID(),
		Name:               s.Name(),
		Description:        textFromString(s.Description()),
		Enabled:            s.Enabled(),
		PingTimeoutMs:      int32(s.PingTimeout().Milliseconds()),
		PollIntervalSec:    int32(s.PollInterval().Seconds()),
		GroupID:            pgUUIDFromUUIDPtr(s.GroupID()),
		AlertsMuted:        s.AlertsMuted(),
		AlertsMutedUntil:   timestamptzFromTimePtr(s.AlertsMutedUntil()),
		AlertAfterFailures: s.AlertAfterFailures(),
		UpdatedAt:          timestamptzFromTime(s.UpdatedAt()),
	}
}

func ToDbServiceGroupID(groupID uuid.UUID) pgtype.UUID {
	return pgUUIDFromUUID(groupID)
}

func FromDbService(row db.Service) *entities.Service {
	return entities.NewService(
		entities.ServiceVariants{
			Name:               row.Name,
			Description:        stringFromText(row.Description),
			Enabled:            row.Enabled,
			PingTimeout:        time.Duration(row.PingTimeoutMs) * time.Millisecond,
			PollInterval:       time.Duration(row.PollIntervalSec) * time.Second,
			GroupID:            uuidPtrFromPgUUID(row.GroupID),
			AlertsMuted:        row.AlertsMuted,
			AlertsMutedUntil:   timePtrFromTimestamptz(row.AlertsMutedUntil),
			AlertAfterFailures: row.AlertAfterFailures,
		},
		entities.Created(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbServiceList(rows []db.Service) []*entities.Service {
	out := make([]*entities.Service, len(rows))
	for i, row := range rows {
		out[i] = FromDbService(row)
	}
	return out
}

func ToDbCreateEndpointParams(endpoint entities.ValidatedEndpoint) db.CreateEndpointParams {
	e := endpoint.Value
	return db.CreateEndpointParams{
		ID:                      e.ID(),
		ServiceID:               e.ServiceID(),
		Name:                    e.Name(),
		Path:                    e.Path(),
		Enabled:                 e.Enabled(),
		ExpectedHttpStatusCodes: e.ExpectedHTTPStatusCodes(),
		CreatedAt:               timestamptzFromTime(e.CreatedAt()),
		UpdatedAt:               timestamptzFromTime(e.UpdatedAt()),
	}
}

func ToDbUpdateEndpointParams(endpoint entities.ValidatedEndpoint) db.UpdateEndpointParams {
	e := endpoint.Value
	return db.UpdateEndpointParams{
		ID:                      e.ID(),
		Name:                    e.Name(),
		Path:                    e.Path(),
		Enabled:                 e.Enabled(),
		ExpectedHttpStatusCodes: e.ExpectedHTTPStatusCodes(),
		UpdatedAt:               timestamptzFromTime(e.UpdatedAt()),
	}
}

func FromDbEndpoint(row db.Endpoint) *entities.Endpoint {
	return entities.NewEndpoint(
		entities.EndpointVariants{
			ServiceID:               row.ServiceID,
			Name:                    row.Name,
			Path:                    row.Path,
			Enabled:                 row.Enabled,
			ExpectedHTTPStatusCodes: row.ExpectedHttpStatusCodes,
		},
		entities.CreatedEndpoint(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbEndpointById(row db.GetEndpointByIdRow) *entities.Endpoint {
	return FromDbEndpoint(db.Endpoint{
		ID:                      row.ID,
		ServiceID:               row.ServiceID,
		Name:                    row.Name,
		Path:                    row.Path,
		Enabled:                 row.Enabled,
		ExpectedHttpStatusCodes: row.ExpectedHttpStatusCodes,
		CreatedAt:               row.CreatedAt,
		UpdatedAt:               row.UpdatedAt,
		DeletedAt:               row.DeletedAt,
	})
}

func FromDbEndpointAllRow(row db.GetAllEndpointsRow) *entities.Endpoint {
	return FromDbEndpoint(db.Endpoint{
		ID:                      row.ID,
		ServiceID:               row.ServiceID,
		Name:                    row.Name,
		Path:                    row.Path,
		Enabled:                 row.Enabled,
		ExpectedHttpStatusCodes: row.ExpectedHttpStatusCodes,
		CreatedAt:               row.CreatedAt,
		UpdatedAt:               row.UpdatedAt,
		DeletedAt:               row.DeletedAt,
	})
}

func FromDbEndpointList(rows []db.Endpoint) []*entities.Endpoint {
	out := make([]*entities.Endpoint, len(rows))
	for i, row := range rows {
		out[i] = FromDbEndpoint(row)
	}
	return out
}

func FromDbEndpointAllList(rows []db.GetAllEndpointsRow) []*entities.Endpoint {
	out := make([]*entities.Endpoint, len(rows))
	for i, row := range rows {
		out[i] = FromDbEndpointAllRow(row)
	}
	return out
}

func ToDbCreateHostParams(host entities.ValidatedHost) db.CreateHostParams {
	h := host.Value
	return db.CreateHostParams{
		ID:        h.ID(),
		ServiceID: h.ServiceID(),
		Value:     h.Value(),
		SortOrder: h.SortOrder(),
		Enabled:   h.Enabled(),
		CreatedAt: timestamptzFromTime(h.CreatedAt()),
		UpdatedAt: timestamptzFromTime(h.UpdatedAt()),
	}
}

func ToDbUpdateHostParams(host entities.ValidatedHost) db.UpdateHostParams {
	h := host.Value
	return db.UpdateHostParams{
		ID:        h.ID(),
		Value:     h.Value(),
		SortOrder: h.SortOrder(),
		Enabled:   h.Enabled(),
		UpdatedAt: timestamptzFromTime(h.UpdatedAt()),
	}
}

func FromDbHost(row db.Host) *entities.Host {
	return entities.NewHost(
		entities.HostVariants{
			ServiceID: row.ServiceID,
			Value:     row.Value,
			SortOrder: row.SortOrder,
			Enabled:   row.Enabled,
		},
		entities.CreatedHost(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbHostById(row db.GetHostByIdRow) *entities.Host {
	return FromDbHost(db.Host{
		ID:        row.ID,
		ServiceID: row.ServiceID,
		Value:     row.Value,
		SortOrder: row.SortOrder,
		Enabled:   row.Enabled,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		DeletedAt: row.DeletedAt,
	})
}

func FromDbHostAllRow(row db.GetAllHostsRow) *entities.Host {
	return FromDbHost(db.Host{
		ID:        row.ID,
		ServiceID: row.ServiceID,
		Value:     row.Value,
		SortOrder: row.SortOrder,
		Enabled:   row.Enabled,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		DeletedAt: row.DeletedAt,
	})
}

func FromDbHostList(rows []db.Host) []*entities.Host {
	out := make([]*entities.Host, len(rows))
	for i, row := range rows {
		out[i] = FromDbHost(row)
	}
	return out
}

func FromDbHostAllList(rows []db.GetAllHostsRow) []*entities.Host {
	out := make([]*entities.Host, len(rows))
	for i, row := range rows {
		out[i] = FromDbHostAllRow(row)
	}
	return out
}

func ToDbUpsertServiceStateParams(state *entities.ServiceState) db.UpsertServiceStateParams {
	return db.UpsertServiceStateParams{
		ServiceID:           state.ServiceID,
		Status:              db.ServiceStatus(state.Status),
		LastCheckAt:         timestamptzFromTime(state.LastCheckAt),
		LastSuccessAt:       timestamptzFromTime(state.LastSuccessAt),
		LastFailureAt:       timestamptzFromTime(state.LastFailureAt),
		ActiveHostID:        pgUUIDFromUUID(state.ActiveHostID),
		ActiveEndpointID:    pgUUIDFromUUID(state.ActiveEndpointID),
		ConsecutiveFailures: state.ConsecutiveFailures,
		UpdatedAt:           timestamptzFromTime(state.UpdatedAt),
	}
}

func FromDbServiceState(row db.ServiceState) *entities.ServiceState {
	return &entities.ServiceState{
		ServiceID:           row.ServiceID,
		Status:              entities.ServiceStatus(row.Status),
		LastCheckAt:         timeFromTimestamptz(row.LastCheckAt),
		LastSuccessAt:       timeFromTimestamptz(row.LastSuccessAt),
		LastFailureAt:       timeFromTimestamptz(row.LastFailureAt),
		ActiveHostID:        uuidFromPgUUID(row.ActiveHostID),
		ActiveEndpointID:    uuidFromPgUUID(row.ActiveEndpointID),
		ConsecutiveFailures: row.ConsecutiveFailures,
		UpdatedAt:           timeFromTimestamptz(row.UpdatedAt),
	}
}
