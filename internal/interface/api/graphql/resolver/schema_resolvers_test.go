package resolver

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces/mocks"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func newResolver(
	serviceUC interfaces.ServiceUseCase,
	groupUC interfaces.GroupUseCase,
	monitoringUC interfaces.MonitoringQueryUseCase,
	dutyUC interfaces.DutyUseCase,
) *Resolver {
	return New(serviceUC, groupUC, monitoringUC, dutyUC, nil)
}

type mockServiceUC struct {
	create        func(ctx context.Context, cmd *command.CreateServiceCommand) (*common.ServiceResult, error)
	update        func(ctx context.Context, cmd *command.UpdateServiceCommand) (*common.ServiceResult, error)
	getByID       func(ctx context.Context, q *query.GetServiceByIDQuery) (*common.ServiceResult, error)
	getByName     func(ctx context.Context, q *query.GetServiceByNameQuery) (*common.ServiceResult, error)
	listHosts     func(ctx context.Context, q *query.GetHostsByServiceIDQuery) ([]*common.HostResult, error)
	listEndpoints func(ctx context.Context, q *query.GetEndpointsByServiceIDQuery) ([]*common.EndpointResult, error)
}

func (m *mockServiceUC) Create(ctx context.Context, cmd *command.CreateServiceCommand) (*common.ServiceResult, error) {
	return m.create(ctx, cmd)
}

func (m *mockServiceUC) Update(ctx context.Context, cmd *command.UpdateServiceCommand) (*common.ServiceResult, error) {
	return m.update(ctx, cmd)
}

func (m *mockServiceUC) Delete(context.Context, *command.DeleteServiceCommand) (*common.DeleteResult, error) {
	panic("not implemented")
}

func (m *mockServiceUC) GetByID(ctx context.Context, q *query.GetServiceByIDQuery) (*common.ServiceResult, error) {
	return m.getByID(ctx, q)
}

func (m *mockServiceUC) GetByName(ctx context.Context, q *query.GetServiceByNameQuery) (*common.ServiceResult, error) {
	return m.getByName(ctx, q)
}

func (m *mockServiceUC) List(context.Context, *query.ListServicesQuery) ([]*common.ServiceResult, error) {
	panic("not implemented")
}

func (m *mockServiceUC) ListHosts(ctx context.Context, q *query.GetHostsByServiceIDQuery) ([]*common.HostResult, error) {
	return m.listHosts(ctx, q)
}

func (m *mockServiceUC) ListEndpoints(ctx context.Context, q *query.GetEndpointsByServiceIDQuery) ([]*common.EndpointResult, error) {
	return m.listEndpoints(ctx, q)
}

type mockMonitoringUC struct {
	getServiceState         func(ctx context.Context, q *query.GetServiceStateQuery) (*common.ServiceStateResult, error)
	getServicesAvailability func(ctx context.Context, q *query.GetServicesAvailabilityQuery) ([]*common.ServiceAvailabilityResult, error)
}

func (m *mockMonitoringUC) GetServiceState(ctx context.Context, q *query.GetServiceStateQuery) (*common.ServiceStateResult, error) {
	return m.getServiceState(ctx, q)
}

func (m *mockMonitoringUC) GetLatestCheckResults(context.Context, *query.GetLatestCheckResultsQuery) ([]*common.CheckResultItem, error) {
	panic("not implemented")
}

func (m *mockMonitoringUC) GetServicesAvailability(ctx context.Context, q *query.GetServicesAvailabilityQuery) ([]*common.ServiceAvailabilityResult, error) {
	if m.getServicesAvailability == nil {
		panic("not implemented")
	}
	return m.getServicesAvailability(ctx, q)
}

func TestQueryResolverServiceNotFoundReturnsNull(t *testing.T) {
	t.Parallel()

	serviceID := uuid.New()
	r := newResolver(&mockServiceUC{
		getByID: func(_ context.Context, q *query.GetServiceByIDQuery) (*common.ServiceResult, error) {
			require.Equal(t, serviceID, q.ID)
			return nil, xerrors.ErrNotFound
		},
	}, nil, nil, nil)

	got, err := r.Query().Service(context.Background(), serviceID.String())
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestQueryResolverServiceByNameNotFoundReturnsNull(t *testing.T) {
	t.Parallel()

	r := newResolver(&mockServiceUC{
		getByName: func(_ context.Context, q *query.GetServiceByNameQuery) (*common.ServiceResult, error) {
			require.Equal(t, "missing", q.Name)
			return nil, xerrors.ErrNotFound
		},
	}, nil, nil, nil)

	got, err := r.Query().ServiceByName(context.Background(), "missing")
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestQueryResolverServiceStateNotFoundReturnsNull(t *testing.T) {
	t.Parallel()

	serviceID := uuid.New()
	r := newResolver(nil, nil, &mockMonitoringUC{
		getServiceState: func(_ context.Context, q *query.GetServiceStateQuery) (*common.ServiceStateResult, error) {
			require.Equal(t, serviceID, q.ServiceID)
			return nil, xerrors.ErrNotFound
		},
	}, nil)

	got, err := r.Query().ServiceState(context.Background(), serviceID.String())
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestServiceResolverStateNotFoundReturnsNull(t *testing.T) {
	t.Parallel()

	serviceID := uuid.New()
	now := time.Now()
	r := newResolver(nil, nil, &mockMonitoringUC{
		getServiceState: func(_ context.Context, q *query.GetServiceStateQuery) (*common.ServiceStateResult, error) {
			require.Equal(t, serviceID, q.ServiceID)
			return nil, xerrors.ErrNotFound
		},
	}, nil)

	obj := &generated.Service{
		ID:        serviceID.String(),
		CreatedAt: new(now),
		UpdatedAt: new(now),
	}
	got, err := r.Service().State(context.Background(), obj)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestQueryResolverServicePropagatesNonNotFoundError(t *testing.T) {
	t.Parallel()

	serviceID := uuid.New()
	wantErr := errors.New("database unavailable")
	r := newResolver(&mockServiceUC{
		getByID: func(context.Context, *query.GetServiceByIDQuery) (*common.ServiceResult, error) {
			return nil, wantErr
		},
	}, nil, nil, nil)

	_, err := r.Query().Service(context.Background(), serviceID.String())
	require.ErrorIs(t, err, wantErr)
}

func TestMutationResolverCreateServiceMapsNestedInputs(t *testing.T) {
	t.Parallel()

	svcID := uuid.Must(uuid.NewV7())
	r := newResolver(&mockServiceUC{
		create: func(_ context.Context, cmd *command.CreateServiceCommand) (*common.ServiceResult, error) {
			require.Equal(t, "api-gateway", cmd.Name)
			require.Len(t, cmd.Hosts, 1)
			require.Nil(t, cmd.Hosts[0].ID)
			require.Equal(t, "https://example.com", cmd.Hosts[0].Value)
			require.Equal(t, int32(2), cmd.Hosts[0].SortOrder)
			require.True(t, cmd.Hosts[0].Enabled)
			require.Len(t, cmd.Endpoints, 1)
			require.Equal(t, "health", cmd.Endpoints[0].Name)
			require.Equal(t, "/health", cmd.Endpoints[0].Path)
			return &common.ServiceResult{ID: svcID, Name: cmd.Name}, nil
		},
	}, nil, nil, nil)

	sortOrder := 2
	got, err := r.Mutation().CreateService(context.Background(), generated.CreateServiceInput{
		Name: "api-gateway",
		Hosts: []*generated.ServiceHostInput{
			{Value: new("https://example.com"), SortOrder: &sortOrder},
		},
		Endpoints: []*generated.ServiceEndpointInput{
			{Name: new("health"), Path: new("/health")},
		},
	})
	require.NoError(t, err)
	require.Empty(t, got.Errors)
	require.Equal(t, svcID.String(), got.Service.ID)
}

func TestMutationResolverUpdateServiceRejectsInvalidHostID(t *testing.T) {
	t.Parallel()

	r := newResolver(&mockServiceUC{}, nil, nil, nil)
	invalidID := "not-a-uuid"
	got, err := r.Mutation().UpdateService(context.Background(), generated.UpdateServiceInput{
		ID:              uuid.Must(uuid.NewV7()).String(),
		Name:            new("api-gateway"),
		Enabled:         new(true),
		PingTimeoutMs:   new(1000),
		PollIntervalSec: new(30),
		Hosts: []*generated.ServiceHostInput{
			{ID: &invalidID, Value: new("https://example.com")},
		},
		Endpoints: []*generated.ServiceEndpointInput{
			{Name: new("health"), Path: new("/health")},
		},
	})
	require.NoError(t, err)
	require.Nil(t, got.Service)
	require.NotEmpty(t, got.Errors)
	require.Equal(t, "VALIDATION_ERROR", got.Errors[0].Code)
}

func TestMutationResolverUpdateServicePartialInputDoesNotPanic(t *testing.T) {
	t.Parallel()

	svcID := uuid.Must(uuid.NewV7())
	r := newResolver(&mockServiceUC{
		update: func(_ context.Context, cmd *command.UpdateServiceCommand) (*common.ServiceResult, error) {
			require.Equal(t, svcID, cmd.ID)
			require.NotNil(t, cmd.Name)
			require.Equal(t, "api-gateway", *cmd.Name)
			require.Nil(t, cmd.Description)
			require.Nil(t, cmd.Enabled)
			require.Nil(t, cmd.PingTimeoutMs)
			require.Nil(t, cmd.PollIntervalSec)
			require.Nil(t, cmd.Hosts)
			require.Nil(t, cmd.Endpoints)
			return &common.ServiceResult{ID: svcID, Name: *cmd.Name}, nil
		},
	}, nil, nil, nil)

	got, err := r.Mutation().UpdateService(context.Background(), generated.UpdateServiceInput{
		ID:   svcID.String(),
		Name: new("api-gateway"),
	})
	require.NoError(t, err)
	require.Empty(t, got.Errors)
	require.NotNil(t, got.Service)
	require.Equal(t, svcID.String(), got.Service.ID)
}

func TestServiceResolverHostsAndEndpointsUseServiceUC(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	hostID := uuid.Must(uuid.NewV7())
	endpointID := uuid.Must(uuid.NewV7())
	r := newResolver(&mockServiceUC{
		listHosts: func(_ context.Context, q *query.GetHostsByServiceIDQuery) ([]*common.HostResult, error) {
			require.Equal(t, serviceID, q.ServiceID)
			return []*common.HostResult{{ID: hostID, ServiceID: serviceID, Value: "https://example.com"}}, nil
		},
		listEndpoints: func(_ context.Context, q *query.GetEndpointsByServiceIDQuery) ([]*common.EndpointResult, error) {
			require.Equal(t, serviceID, q.ServiceID)
			return []*common.EndpointResult{{ID: endpointID, ServiceID: serviceID, Name: "health", Path: "/health"}}, nil
		},
	}, nil, nil, nil)

	obj := &generated.Service{ID: serviceID.String()}
	hosts, err := r.Service().Hosts(context.Background(), obj)
	require.NoError(t, err)
	require.Len(t, hosts, 1)
	require.Equal(t, hostID.String(), hosts[0].ID)

	endpoints, err := r.Service().Endpoints(context.Background(), obj)
	require.NoError(t, err)
	require.Len(t, endpoints, 1)
	require.Equal(t, endpointID.String(), endpoints[0].ID)
}

func TestQueryResolverServicesAvailabilityRejectsInvalidID(t *testing.T) {
	t.Parallel()

	r := newResolver(nil, nil, &mockMonitoringUC{}, nil)
	_, err := r.Query().ServicesAvailability(
		context.Background(),
		[]string{"not-a-uuid"},
		time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
		time.Date(2024, 6, 1, 14, 0, 0, 0, time.UTC),
	)
	require.Error(t, err)
}

func TestQueryResolverServicesAvailabilityMapsResult(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	from := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	to := from.Add(2 * time.Hour)
	r := newResolver(nil, nil, &mockMonitoringUC{
		getServicesAvailability: func(_ context.Context, q *query.GetServicesAvailabilityQuery) ([]*common.ServiceAvailabilityResult, error) {
			require.Equal(t, []uuid.UUID{serviceID}, q.ServiceIDs)
			require.Equal(t, from, q.From)
			require.Equal(t, to, q.To)
			return []*common.ServiceAvailabilityResult{{
				ServiceID:     serviceID,
				From:          from,
				To:            to,
				BucketSec:     60,
				UptimePercent: 50,
				Buckets: []*common.AvailabilityBucketResult{{
					StartedAt:    from,
					EndedAt:      from.Add(time.Minute),
					Status:       entities.ServiceStatusHealthy,
					RunCount:     2,
					HealthyCount: 1,
				}},
			}}, nil
		},
	}, nil)

	got, err := r.Query().ServicesAvailability(context.Background(), []string{serviceID.String()}, from, to)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, serviceID.String(), got[0].ServiceID)
	require.Equal(t, 60, got[0].BucketSec)
	require.Equal(t, 50.0, got[0].UptimePercent)
	require.Len(t, got[0].Buckets, 1)
	require.Equal(t, generated.ServiceStatusHealthy, got[0].Buckets[0].Status)
}

func TestQueryResolverDutyToday(t *testing.T) {
	t.Parallel()

	memberID := uuid.Must(uuid.NewV7())
	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().Today(mock.Anything).Return(&common.DutyTodayResult{
		Date: "2026-01-05",
		Assignments: []*common.DutyAssignmentResult{{
			Member: &common.DutyMemberResult{
				ID:          memberID,
				DisplayName: "Ivan",
				Role:        entities.DutyMemberRoleDev,
				Enabled:     true,
			},
			Role: entities.DutyMemberRoleDev,
		}},
	}, nil)

	got, err := newResolver(nil, nil, nil, uc).Query().DutyToday(context.Background())
	require.NoError(t, err)
	require.Equal(t, "2026-01-05", got.Date)
	require.Len(t, got.Assignments, 1)
	require.Equal(t, memberID.String(), got.Assignments[0].Member.ID)
	require.Equal(t, generated.DutyMemberRoleDev, got.Assignments[0].Role)
}

func TestQueryResolverDutyMembers(t *testing.T) {
	t.Parallel()

	memberID := uuid.Must(uuid.NewV7())
	username := "qa_user"
	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().ListMembers(mock.Anything).Return([]*common.DutyMemberResult{{
		ID:               memberID,
		DisplayName:      "Petr",
		TelegramUsername: &username,
		Role:             entities.DutyMemberRoleQA,
		Enabled:          true,
	}}, nil)

	got, err := newResolver(nil, nil, nil, uc).Query().DutyMembers(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, memberID.String(), got[0].ID)
	require.Equal(t, "Petr", got[0].DisplayName)
	require.Equal(t, username, *got[0].TelegramUsername)
	require.Equal(t, generated.DutyMemberRoleQa, got[0].Role)
}

func TestQueryResolverDutyCalendar(t *testing.T) {
	t.Parallel()

	memberID := uuid.Must(uuid.NewV7())
	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().Calendar(mock.Anything, &query.DutyCalendarQuery{From: "2026-01-05", To: "2026-01-06"}).
		Return(&common.DutyCalendarResult{
			From: "2026-01-05",
			To:   "2026-01-06",
			Days: []*common.DutyDayResult{{
				Date:      "2026-01-05",
				Weekday:   1,
				IsWeekend: false,
				Assignments: []*common.DutyAssignmentResult{{
					Member: &common.DutyMemberResult{ID: memberID, DisplayName: "Ivan", Role: entities.DutyMemberRoleDev},
					Role:   entities.DutyMemberRoleDev,
				}},
			}},
			Members: []*common.DutyMemberResult{{ID: memberID, DisplayName: "Ivan", Role: entities.DutyMemberRoleDev}},
		}, nil)

	got, err := newResolver(nil, nil, nil, uc).Query().DutyCalendar(context.Background(), "2026-01-05", "2026-01-06")
	require.NoError(t, err)
	require.Equal(t, "2026-01-05", got.From)
	require.Len(t, got.Days, 1)
	require.Equal(t, memberID.String(), got.Days[0].Assignments[0].Member.ID)
	require.Len(t, got.Members, 1)
}

func TestMutationResolverSetDutyMapsPayload(t *testing.T) {
	t.Parallel()

	memberID := uuid.Must(uuid.NewV7())
	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().SetDuty(mock.Anything, &command.SetDutyCommand{Date: "2026-01-05", MemberID: memberID}).
		Return(&common.DutyDayResult{
			Date:    "2026-01-05",
			Weekday: 1,
			Assignments: []*common.DutyAssignmentResult{{
				Member: &common.DutyMemberResult{ID: memberID, DisplayName: "Ivan", Role: entities.DutyMemberRoleDev},
				Role:   entities.DutyMemberRoleDev,
			}},
		}, nil)

	got, err := newResolver(nil, nil, nil, uc).Mutation().SetDuty(context.Background(), generated.SetDutyInput{
		Date:     "2026-01-05",
		MemberID: memberID.String(),
	})
	require.NoError(t, err)
	require.Empty(t, got.Errors)
	require.Equal(t, "2026-01-05", got.Day.Date)
	require.Equal(t, memberID.String(), got.Day.Assignments[0].Member.ID)
}

func TestMutationResolverSetDutyWeekMapsPayload(t *testing.T) {
	t.Parallel()

	memberID := uuid.Must(uuid.NewV7())
	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().SetDutyWeek(mock.Anything, &command.SetDutyWeekCommand{Date: "2026-01-07", MemberID: memberID}).
		Return(&common.DutyCalendarResult{
			From: "2026-01-05",
			To:   "2026-01-11",
			Days: []*common.DutyDayResult{
				{Date: "2026-01-05"},
				{Date: "2026-01-06"},
			},
		}, nil)

	got, err := newResolver(nil, nil, nil, uc).Mutation().SetDutyWeek(context.Background(), generated.SetDutyWeekInput{
		Date:     "2026-01-07",
		MemberID: memberID.String(),
	})
	require.NoError(t, err)
	require.Empty(t, got.Errors)
	require.Equal(t, "2026-01-05", got.Calendar.From)
	require.Len(t, got.Calendar.Days, 2)
}

func TestMutationResolverClearDutyWeekMapsPayload(t *testing.T) {
	t.Parallel()

	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().ClearDutyWeek(mock.Anything, &command.ClearDutyWeekCommand{
		Date: "2026-01-07",
		Role: entities.DutyMemberRoleQA,
	}).Return(&common.DutyCalendarResult{
		From: "2026-01-05",
		To:   "2026-01-11",
		Days: []*common.DutyDayResult{{Date: "2026-01-05"}},
	}, nil)

	got, err := newResolver(nil, nil, nil, uc).Mutation().ClearDutyWeek(context.Background(), generated.ClearDutyWeekInput{
		Date: "2026-01-07",
		Role: generated.DutyMemberRoleQa,
	})
	require.NoError(t, err)
	require.Empty(t, got.Errors)
	require.Equal(t, "2026-01-05", got.Calendar.From)
}

func TestMutationResolverSetVacationAndSwapDutiesMapPayload(t *testing.T) {
	t.Parallel()

	memberID := uuid.Must(uuid.NewV7())
	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().SetVacation(mock.Anything, &command.SetVacationCommand{
		MemberID: memberID,
		From:     "2026-01-05",
		To:       "2026-01-06",
	}).Return(&common.DutyCalendarResult{
		From: "2026-01-05",
		To:   "2026-01-06",
		Days: []*common.DutyDayResult{{
			Date: "2026-01-05",
			Vacations: []*common.DutyMemberResult{{
				ID:          memberID,
				DisplayName: "Ivan",
				Role:        entities.DutyMemberRoleDev,
			}},
		}},
	}, nil)
	uc.EXPECT().SwapDuties(mock.Anything, &command.SwapDutiesCommand{
		DateA: "2026-01-05",
		DateB: "2026-01-06",
	}).Return(&common.DutyCalendarResult{
		From: "2026-01-05",
		To:   "2026-01-06",
		Days: []*common.DutyDayResult{
			{Date: "2026-01-05"},
			{Date: "2026-01-06"},
		},
	}, nil)

	r := newResolver(nil, nil, nil, uc)
	vacation, err := r.Mutation().SetVacation(context.Background(), generated.SetVacationInput{
		MemberID: memberID.String(),
		From:     "2026-01-05",
		To:       "2026-01-06",
	})
	require.NoError(t, err)
	require.Empty(t, vacation.Errors)
	require.Equal(t, "2026-01-05", vacation.Calendar.From)
	require.Equal(t, memberID.String(), vacation.Calendar.Days[0].Vacations[0].ID)

	swapped, err := r.Mutation().SwapDuties(context.Background(), generated.SwapDutiesInput{
		DateA: "2026-01-05",
		DateB: "2026-01-06",
	})
	require.NoError(t, err)
	require.Empty(t, swapped.Errors)
	require.Len(t, swapped.Calendar.Days, 2)
}

func TestMutationResolverDutyInvalidUUIDAndValidation(t *testing.T) {
	t.Parallel()

	r := newResolver(nil, nil, nil, mocks.NewMockDutyUseCase(t))
	invalid, err := r.Mutation().SetDuty(context.Background(), generated.SetDutyInput{
		Date:     "2026-01-05",
		MemberID: "not-a-uuid",
	})
	require.NoError(t, err)
	require.Nil(t, invalid.Day)
	require.NotEmpty(t, invalid.Errors)
	require.Equal(t, "VALIDATION_ERROR", invalid.Errors[0].Code)

	memberID := uuid.Must(uuid.NewV7())
	uc := mocks.NewMockDutyUseCase(t)
	uc.EXPECT().SetDuty(mock.Anything, &command.SetDutyCommand{Date: "nope", MemberID: memberID}).
		Return(nil, xerrors.ErrValidation)

	validation, err := newResolver(nil, nil, nil, uc).Mutation().SetDuty(context.Background(), generated.SetDutyInput{
		Date:     "nope",
		MemberID: memberID.String(),
	})
	require.NoError(t, err)
	require.Nil(t, validation.Day)
	require.NotEmpty(t, validation.Errors)
	require.Equal(t, "VALIDATION_ERROR", validation.Errors[0].Code)
}
