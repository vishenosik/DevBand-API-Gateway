package dto

import (
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbUpsertAlertStateParams(state *entities.AlertState) db.UpsertAlertStateParams {
	return db.UpsertAlertStateParams{
		ServiceID:      state.ServiceID,
		IncidentStatus: textFromString(string(state.IncidentStatus)),
		NotifiedAt:     timestamptzFromTime(state.NotifiedAt),
		UpdatedAt:      timestamptzFromTime(state.UpdatedAt),
	}
}

func FromDbAlertState(row db.AlertState) *entities.AlertState {
	return &entities.AlertState{
		ServiceID:      row.ServiceID,
		IncidentStatus: entities.ServiceStatus(stringFromText(row.IncidentStatus)),
		NotifiedAt:     timeFromTimestamptz(row.NotifiedAt),
		UpdatedAt:      timeFromTimestamptz(row.UpdatedAt),
	}
}
