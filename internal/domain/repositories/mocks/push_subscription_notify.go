package mocks

import (
	"context"

	"github.com/google/uuid"
	mock "github.com/stretchr/testify/mock"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func (_mock *MockPushSubscriptionRepository) FindByEndpoint(
	ctx context.Context,
	endpoint string,
) (*entities.PushSubscription, error) {
	ret := _mock.Called(ctx, endpoint)

	if len(ret) == 0 {
		panic("no return value specified for FindByEndpoint")
	}

	var r0 *entities.PushSubscription
	var r1 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string) (*entities.PushSubscription, error)); ok {
		return returnFunc(ctx, endpoint)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context, string) *entities.PushSubscription); ok {
		r0 = returnFunc(ctx, endpoint)
	} else if ret.Get(0) != nil {
		r0 = ret.Get(0).(*entities.PushSubscription)
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context, string) error); ok {
		r1 = returnFunc(ctx, endpoint)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}

type MockPushSubscriptionRepository_FindByEndpoint_Call struct {
	*mock.Call
}

func (_e *MockPushSubscriptionRepository_Expecter) FindByEndpoint(
	ctx any,
	endpoint any,
) *MockPushSubscriptionRepository_FindByEndpoint_Call {
	return &MockPushSubscriptionRepository_FindByEndpoint_Call{Call: _e.mock.On("FindByEndpoint", ctx, endpoint)}
}

func (_c *MockPushSubscriptionRepository_FindByEndpoint_Call) Run(
	run func(ctx context.Context, endpoint string),
) *MockPushSubscriptionRepository_FindByEndpoint_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		run(arg0, arg1)
	})
	return _c
}

func (_c *MockPushSubscriptionRepository_FindByEndpoint_Call) Return(
	pushSubscription *entities.PushSubscription,
	err error,
) *MockPushSubscriptionRepository_FindByEndpoint_Call {
	_c.Call.Return(pushSubscription, err)
	return _c
}

func (_c *MockPushSubscriptionRepository_FindByEndpoint_Call) RunAndReturn(
	run func(ctx context.Context, endpoint string) (*entities.PushSubscription, error),
) *MockPushSubscriptionRepository_FindByEndpoint_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *MockPushSubscriptionRepository) SetNotifySubscriptionID(
	ctx context.Context,
	endpoint string,
	notifySubscriptionID uuid.UUID,
) error {
	ret := _mock.Called(ctx, endpoint, notifySubscriptionID)

	if len(ret) == 0 {
		panic("no return value specified for SetNotifySubscriptionID")
	}

	var r0 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, uuid.UUID) error); ok {
		r0 = returnFunc(ctx, endpoint, notifySubscriptionID)
	} else {
		r0 = ret.Error(0)
	}
	return r0
}

type MockPushSubscriptionRepository_SetNotifySubscriptionID_Call struct {
	*mock.Call
}

func (_e *MockPushSubscriptionRepository_Expecter) SetNotifySubscriptionID(
	ctx any,
	endpoint any,
	notifySubscriptionID any,
) *MockPushSubscriptionRepository_SetNotifySubscriptionID_Call {
	return &MockPushSubscriptionRepository_SetNotifySubscriptionID_Call{
		Call: _e.mock.On("SetNotifySubscriptionID", ctx, endpoint, notifySubscriptionID),
	}
}

func (_c *MockPushSubscriptionRepository_SetNotifySubscriptionID_Call) Run(
	run func(ctx context.Context, endpoint string, notifySubscriptionID uuid.UUID),
) *MockPushSubscriptionRepository_SetNotifySubscriptionID_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		var arg2 uuid.UUID
		if args[2] != nil {
			arg2 = args[2].(uuid.UUID)
		}
		run(arg0, arg1, arg2)
	})
	return _c
}

func (_c *MockPushSubscriptionRepository_SetNotifySubscriptionID_Call) Return(
	err error,
) *MockPushSubscriptionRepository_SetNotifySubscriptionID_Call {
	_c.Call.Return(err)
	return _c
}

func (_c *MockPushSubscriptionRepository_SetNotifySubscriptionID_Call) RunAndReturn(
	run func(ctx context.Context, endpoint string, notifySubscriptionID uuid.UUID) error,
) *MockPushSubscriptionRepository_SetNotifySubscriptionID_Call {
	_c.Call.Return(run)
	return _c
}
