package xerrors

import "github.com/vishenosik/xerrors"

func PingTimeoutInvalidError() error {
	return xerrors.Validation("services.ping_timeout_invalid", nil)
}

func PollIntervalInvalidError() error {
	return xerrors.Validation("services.poll_interval_invalid", nil)
}

func AlertAfterFailuresInvalidError() error {
	return xerrors.Validation("services.alert_after_failures_invalid", nil)
}

func ServiceMustHaveHostAndEndpointError() error {
	return xerrors.Validation("services.must_have_host_and_endpoint", nil)
}

func DuplicateEndpointNameError(name string) error {
	return xerrors.Validation("services.duplicate_endpoint_name", map[string]any{
		"Name": name,
	})
}

func ServiceLimitReachedError(limit int) error {
	return xerrors.Conflict("services.limit_reached", map[string]any{
		"Limit": limit,
	})
}
