package query

import "github.com/google/uuid"

type GetServiceByIDQuery struct {
	ID uuid.UUID
}

type GetServiceByNameQuery struct {
	Name string
}

type GetHostByIDQuery struct {
	ID uuid.UUID
}

type GetHostsByServiceIDQuery struct {
	ServiceID uuid.UUID
}

type GetEndpointByIDQuery struct {
	ID uuid.UUID
}

type GetEndpointsByServiceIDQuery struct {
	ServiceID uuid.UUID
}

type GetGroupByIDQuery struct {
	ID uuid.UUID
}

type ListServicesQuery struct {
	GroupID *uuid.UUID
}
