package gqlmapper

import (
	"testing"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func TestService(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   *common.ServiceResult
		want *generated.Service
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in: &common.ServiceResult{
				ID:              id,
				Name:            "api-gateway",
				Description:     "public API",
				Enabled:         true,
				PingTimeoutMs:   1500,
				PollIntervalSec: 90,
				CreatedAt:       createdAt,
				UpdatedAt:       updatedAt,
			},
			want: &generated.Service{
				ID:                 id.String(),
				Name:               new("api-gateway"),
				Description:        new("public API"),
				Enabled:            new(true),
				PingTimeoutMs:      new(1500),
				PollIntervalSec:    new(90),
				AlertsMuted:        new(false),
				AlertAfterFailures: new(0),
				CreatedAt:          new(createdAt),
				UpdatedAt:          new(updatedAt),
			},
		},
		{
			name: "maps group id",
			in: &common.ServiceResult{
				ID:      id,
				Name:    "api",
				GroupID: new(id),
			},
			want: &generated.Service{
				ID:                 id.String(),
				Name:               new("api"),
				Enabled:            new(false),
				PingTimeoutMs:      new(0),
				PollIntervalSec:    new(0),
				GroupID:            new(id.String()),
				AlertsMuted:        new(false),
				AlertAfterFailures: new(0),
				CreatedAt:          new(time.Time{}),
				UpdatedAt:          new(time.Time{}),
			},
		},
		{
			name: "empty description omitted",
			in: &common.ServiceResult{
				ID:   id,
				Name: "api",
			},
			want: &generated.Service{
				ID:                 id.String(),
				Name:               new("api"),
				Description:        nil,
				Enabled:            new(false),
				PingTimeoutMs:      new(0),
				PollIntervalSec:    new(0),
				AlertsMuted:        new(false),
				AlertAfterFailures: new(0),
				CreatedAt:          new(time.Time{}),
				UpdatedAt:          new(time.Time{}),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, Service(tc.in))
		})
	}
}

func TestHost(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	serviceID := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 2, 1, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 2, 2, 8, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   *common.HostResult
		want *generated.Host
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in: &common.HostResult{
				ID:        id,
				ServiceID: serviceID,
				Value:     "10.0.0.1",
				SortOrder: 3,
				Enabled:   true,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: &generated.Host{
				ID:        id.String(),
				ServiceID: serviceID.String(),
				Value:     new("10.0.0.1"),
				SortOrder: new(3),
				Enabled:   new(true),
				CreatedAt: new(createdAt),
				UpdatedAt: new(updatedAt),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, Host(tc.in))
		})
	}
}

func TestHosts(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	serviceID := uuid.Must(uuid.NewV7())
	item := &common.HostResult{ID: id, ServiceID: serviceID, Value: "host"}

	require.Equal(t, []*generated.Host{}, Hosts(nil))
	require.Equal(t, []*generated.Host{nil}, Hosts([]*common.HostResult{nil}))
	require.Equal(t, []*generated.Host{Host(item)}, Hosts([]*common.HostResult{item}))
}

func TestEndpoint(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	serviceID := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 3, 1, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 3, 2, 8, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   *common.EndpointResult
		want *generated.Endpoint
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in: &common.EndpointResult{
				ID:                      id,
				ServiceID:               serviceID,
				Name:                    "health",
				Path:                    "/health",
				Enabled:                 false,
				ExpectedHTTPStatusCodes: []int32{200},
				CreatedAt:               createdAt,
				UpdatedAt:               updatedAt,
			},
			want: &generated.Endpoint{
				ID:                      id.String(),
				ServiceID:               serviceID.String(),
				Name:                    new("health"),
				Path:                    new("/health"),
				Enabled:                 new(false),
				ExpectedHTTPStatusCodes: []int{200},
				CreatedAt:               new(createdAt),
				UpdatedAt:               new(updatedAt),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, Endpoint(tc.in))
		})
	}
}

func TestEndpoints(t *testing.T) {
	t.Parallel()

	item := &common.EndpointResult{
		ID:        uuid.Must(uuid.NewV7()),
		ServiceID: uuid.Must(uuid.NewV7()),
		Name:      "ready",
		Path:      "/ready",
	}

	require.Equal(t, []*generated.Endpoint{}, Endpoints(nil))
	require.Equal(t, []*generated.Endpoint{nil}, Endpoints([]*common.EndpointResult{nil}))
	require.Equal(t, []*generated.Endpoint{Endpoint(item)}, Endpoints([]*common.EndpointResult{item}))
}

func TestParseID(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	got, err := ParseID(id.String())
	require.NoError(t, err)
	require.Equal(t, id, got)

	_, err = ParseID("not-a-uuid")
	require.Error(t, err)
}

func TestServiceHostInputs(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())

	t.Run("nil", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceHostInputs(nil)
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceHostInputs([]*generated.ServiceHostInput{})
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("defaults and explicit values", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceHostInputs([]*generated.ServiceHostInput{
			{Value: new("10.0.0.1")},
			{
				ID:        new(id.String()),
				Value:     new("10.0.0.2"),
				SortOrder: new(4),
				Enabled:   new(false),
			},
		})
		require.NoError(t, err)
		require.Equal(t, []command.ServiceHostInput{
			{Value: "10.0.0.1", SortOrder: 0, Enabled: true},
			{ID: new(id), Value: "10.0.0.2", SortOrder: 4, Enabled: false},
		}, got)
	})

	t.Run("empty id treated as absent", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceHostInputs([]*generated.ServiceHostInput{
			{ID: new(""), Value: new("host")},
		})
		require.NoError(t, err)
		require.Nil(t, got[0].ID)
	})

	t.Run("nil item", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceHostInputs([]*generated.ServiceHostInput{nil})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
	})

	t.Run("missing value", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceHostInputs([]*generated.ServiceHostInput{{}})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
	})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceHostInputs([]*generated.ServiceHostInput{
			{ID: new("bad"), Value: new("host")},
		})
		require.Error(t, err)
		require.Nil(t, got)
	})
}

func TestServiceEndpointInputs(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())

	t.Run("nil", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs(nil)
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("maps fields", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{
			{Name: new("health"), Path: new("/health")},
			{
				ID:      new(id.String()),
				Name:    new("ready"),
				Path:    new("/ready"),
				Enabled: new(false),
			},
		})
		require.NoError(t, err)
		require.Equal(t, []command.ServiceEndpointInput{
			{Name: "health", Path: "/health", Enabled: true, ExpectedHTTPStatusCodes: []int32{200}},
			{ID: new(id), Name: "ready", Path: "/ready", Enabled: false, ExpectedHTTPStatusCodes: []int32{200}},
		}, got)
	})

	t.Run("omitted expected status defaults to 200", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{
			{Name: new("health"), Path: new("/health")},
		})
		require.NoError(t, err)
		require.Equal(t, []int32{200}, got[0].ExpectedHTTPStatusCodes)
	})

	t.Run("explicit 403", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{
			{Name: new("secret"), Path: new("/secret"), ExpectedHTTPStatusCodes: []int{403}},
		})
		require.NoError(t, err)
		require.Equal(t, []int32{403}, got[0].ExpectedHTTPStatusCodes)
	})

	t.Run("multiple expected codes", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{
			{Name: new("secret"), Path: new("/secret"), ExpectedHTTPStatusCodes: []int{200, 403}},
		})
		require.NoError(t, err)
		require.Equal(t, []int32{200, 403}, got[0].ExpectedHTTPStatusCodes)
	})

	t.Run("nil item", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{nil})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
	})

	t.Run("missing name", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{
			{Path: new("/health")},
		})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
	})

	t.Run("missing path", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{
			{Name: new("health")},
		})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
	})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		got, err := ServiceEndpointInputs([]*generated.ServiceEndpointInput{
			{ID: new("bad"), Name: new("health"), Path: new("/health")},
		})
		require.Error(t, err)
		require.Nil(t, got)
	})
}

func TestServiceGroup(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   *common.GroupResult
		want *generated.ServiceGroup
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in: &common.GroupResult{
				ID:          id,
				Name:        "core",
				Description: "core services",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			},
			want: &generated.ServiceGroup{
				ID:          id.String(),
				Name:        "core",
				Description: new("core services"),
				CreatedAt:   new(createdAt),
				UpdatedAt:   new(updatedAt),
			},
		},
		{
			name: "empty description omitted",
			in: &common.GroupResult{
				ID:   id,
				Name: "core",
			},
			want: &generated.ServiceGroup{
				ID:          id.String(),
				Name:        "core",
				Description: nil,
				CreatedAt:   new(time.Time{}),
				UpdatedAt:   new(time.Time{}),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, ServiceGroup(tc.in))
		})
	}
}

func TestOptionalCreateGroupID(t *testing.T) {
	t.Parallel()

	t.Run("nil is ungrouped", func(t *testing.T) {
		t.Parallel()
		got, err := OptionalCreateGroupID(nil)
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("empty string is ungrouped", func(t *testing.T) {
		t.Parallel()
		got, err := OptionalCreateGroupID(new(""))
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("valid uuid", func(t *testing.T) {
		t.Parallel()
		id := uuid.Must(uuid.NewV7())
		got, err := OptionalCreateGroupID(new(id.String()))
		require.NoError(t, err)
		require.Equal(t, &id, got)
	})

	t.Run("invalid uuid", func(t *testing.T) {
		t.Parallel()
		got, err := OptionalCreateGroupID(new("bad"))
		require.Error(t, err)
		require.Nil(t, got)
	})
}

func TestOptionalUpdateGroupID(t *testing.T) {
	t.Parallel()

	t.Run("omitted is no change", func(t *testing.T) {
		t.Parallel()
		got, err := OptionalUpdateGroupID(graphql.Omittable[*string]{})
		require.NoError(t, err)
		require.Equal(t, command.OptionalGroupID{}, got)
		require.False(t, got.Set)
	})

	t.Run("null unassigns", func(t *testing.T) {
		t.Parallel()
		got, err := OptionalUpdateGroupID(graphql.OmittableOf[*string](nil))
		require.NoError(t, err)
		require.True(t, got.Set)
		require.Nil(t, got.Value)
	})

	t.Run("empty string unassigns", func(t *testing.T) {
		t.Parallel()
		got, err := OptionalUpdateGroupID(graphql.OmittableOf(new("")))
		require.NoError(t, err)
		require.True(t, got.Set)
		require.Nil(t, got.Value)
	})

	t.Run("valid uuid assigns", func(t *testing.T) {
		t.Parallel()
		id := uuid.Must(uuid.NewV7())
		got, err := OptionalUpdateGroupID(graphql.OmittableOf(new(id.String())))
		require.NoError(t, err)
		require.True(t, got.Set)
		require.Equal(t, &id, got.Value)
	})

	t.Run("invalid uuid", func(t *testing.T) {
		t.Parallel()
		got, err := OptionalUpdateGroupID(graphql.OmittableOf(new("bad")))
		require.Error(t, err)
		require.Equal(t, command.OptionalGroupID{}, got)
	})
}

func TestOptionalUpdateTime(t *testing.T) {
	t.Parallel()

	t.Run("omitted is no change", func(t *testing.T) {
		t.Parallel()
		got := OptionalUpdateTime(graphql.Omittable[*time.Time]{})
		require.Equal(t, command.OptionalTime{}, got)
		require.False(t, got.Set)
	})

	t.Run("null clears mute-until", func(t *testing.T) {
		t.Parallel()
		got := OptionalUpdateTime(graphql.OmittableOf[*time.Time](nil))
		require.True(t, got.Set)
		require.Nil(t, got.Value)
	})

	t.Run("value present uses UTC", func(t *testing.T) {
		t.Parallel()
		loc := time.FixedZone("UTC+4", 4*60*60)
		raw := time.Date(2024, 6, 1, 12, 0, 0, 0, loc)
		got := OptionalUpdateTime(graphql.OmittableOf(&raw))
		require.True(t, got.Set)
		require.NotNil(t, got.Value)
		require.Equal(t, raw.UTC(), *got.Value)
		require.Equal(t, time.UTC, got.Value.Location())
	})
}
