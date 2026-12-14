package xerrors

import "github.com/vishenosik/xerrors"

func PathRequiredError() error {
	return xerrors.Validation("endpoints.path_required", nil)
}

func PathMustStartWithSlashError() error {
	return xerrors.Validation("endpoints.path_must_start_with_slash", nil)
}

func ExpectedHTTPStatusCodesRequiredError() error {
	return xerrors.Validation("endpoints.expected_http_status_codes_required", nil)
}

func ExpectedHTTPStatusCodeInvalidError(code int32) error {
	return xerrors.Validation("endpoints.expected_http_status_code_invalid", map[string]any{
		"Code": code,
	})
}
