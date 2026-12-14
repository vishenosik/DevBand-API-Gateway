package xerrors

import "github.com/vishenosik/xerrors"

func DutyMemberOnVacationError() error {
	return xerrors.Validation("duty.member_on_vacation", nil)
}

func DutyDisplayNameRequiredError() error {
	return xerrors.Validation("duty.display_name_required", nil)
}

func DutyDisplayNameTooLongError() error {
	return xerrors.Validation("duty.display_name_too_long", nil)
}

func DutyTelegramUsernameInvalidError() error {
	return xerrors.Validation("duty.telegram_username_invalid", nil)
}

func DutyMemberRoleInvalidError() error {
	return xerrors.Validation("duty.member_role_invalid", nil)
}

func DutyMemberIDRequiredError() error {
	return xerrors.Validation("duty.member_id_required", nil)
}

func DutyDateRequiredError() error {
	return xerrors.Validation("duty.date_required", nil)
}

func DutyEntryKindInvalidError() error {
	return xerrors.Validation("duty.entry_kind_invalid", nil)
}

func DutyHolidayDateRequiredError() error {
	return xerrors.Validation("duty.holiday_date_required", nil)
}

func DutyHolidayNameRequiredError() error {
	return xerrors.Validation("duty.holiday_name_required", nil)
}

func DutyHolidayNameTooLongError() error {
	return xerrors.Validation("duty.holiday_name_too_long", nil)
}

func DutyHolidayTimestampsRequiredError() error {
	return xerrors.Validation("duty.holiday_timestamps_required", nil)
}

func DutyHolidayCreatedAfterUpdatedError() error {
	return xerrors.Validation("duty.holiday_created_after_updated", nil)
}

func DutyInvalidDateError(raw string) error {
	return xerrors.Validation("duty.invalid_date", map[string]any{
		"Date": raw,
	})
}

func DutyDateRangeInvertedError() error {
	return xerrors.Validation("duty.date_range_inverted", nil)
}

func DutyDateRangeTooLongError(maxDays int) error {
	return xerrors.Validation("duty.date_range_too_long", map[string]any{
		"MaxDays": maxDays,
	})
}

func DutyInvalidNotifyTimeError(raw string) error {
	return xerrors.Validation("duty.invalid_notify_time", map[string]any{
		"Time": raw,
	})
}
