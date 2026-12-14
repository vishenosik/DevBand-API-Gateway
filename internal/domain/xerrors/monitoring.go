package xerrors

import "github.com/vishenosik/xerrors"

func AvailabilityToMustBeAfterFromError() error {
	return xerrors.Validation("monitoring.to_must_be_after_from", nil)
}

func AvailabilityWindowTooShortError() error {
	return xerrors.Validation("monitoring.window_too_short", nil)
}

func AvailabilityWindowTooLongError() error {
	return xerrors.Validation("monitoring.window_too_long", nil)
}
