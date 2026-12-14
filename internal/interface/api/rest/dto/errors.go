package dto

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/domain/xerrors/locales"
	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

var (
	ErrInvalidRequestBody = xerrors.InvalidRequestBodyError()
	ErrInvalidID          = xerrors.InvalidIDError()
)

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details"`
}

func FromError(ctx context.Context, err error) (int, ErrorResponse) {
	if err == nil {
		return http.StatusInternalServerError, internalResponse(ctx)
	}

	items := flattenErrors(err)
	if len(items) == 0 {
		return http.StatusInternalServerError, internalResponse(ctx)
	}

	messages := make([]string, 0, len(items))
	for i, item := range items {
		items[i] = normalizeTransportError(item)
		messages = append(messages, localizeError(ctx, items[i]))
	}

	status := xerrors.ToHTTPStatus(items[0])
	details := messages[0]
	if len(messages) > 1 {
		details = strings.Join(messages, "; ")
	}

	if status == http.StatusInternalServerError {
		return status, internalResponse(ctx)
	}

	return status, ErrorResponse{
		Code:    status,
		Message: messages[0],
		Details: details,
	}
}

func flattenErrors(err error) []error {
	if err == nil {
		return nil
	}

	multi, ok := errors.AsType[*multierror.Error](err)
	if ok {
		return append([]error(nil), multi.Errors...)
	}
	return []error{err}
}

func localizeError(ctx context.Context, err error) string {
	localizable, ok := errors.AsType[*xerrors.LocalizableError](err)
	if ok {
		return xerrors.Localize(ctx, localizable)
	}
	return i18n.TranslateBundle(ctx, locales.GetBundle(), xerrors.ToI18nID(err))
}

func normalizeTransportError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidRequestBody) || isJSONDecodeError(err):
		return xerrors.InvalidRequestBodyError()
	case errors.Is(err, ErrInvalidID) || isUUIDParseError(err):
		return xerrors.InvalidIDError()
	default:
		return err
	}
}

func internalResponse(ctx context.Context) ErrorResponse {
	msg := i18n.TranslateBundle(ctx, locales.GetBundle(), xerrors.ToI18nID(xerrors.ErrInternal))
	return ErrorResponse{
		Code:    http.StatusInternalServerError,
		Message: msg,
		Details: msg,
	}
}

func isJSONDecodeError(err error) bool {
	var syntax *json.SyntaxError
	var unmarshalType *json.UnmarshalTypeError
	if errors.As(err, &syntax) || errors.As(err, &unmarshalType) {
		return true
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

func isUUIDParseError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "invalid UUID")
}
