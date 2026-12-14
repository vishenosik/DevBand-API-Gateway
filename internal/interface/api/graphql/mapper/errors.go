package gqlmapper

import (
	"context"
	"errors"

	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/domain/xerrors/locales"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

func UserErrors(ctx context.Context, err error) []*generated.UserError {
	if err == nil {
		return nil
	}

	result := make([]*generated.UserError, 0)

	multi, ok := errors.AsType[*multierror.Error](err)
	if ok {
		for _, err := range multi.Errors {
			result = append(result, userError(ctx, err))
		}
		return result
	}

	result = append(result, userError(ctx, err))
	return result
}

func userError(ctx context.Context, err error) *generated.UserError {
	localizable, ok := errors.AsType[*xerrors.LocalizableError](err)
	if ok {
		return &generated.UserError{
			Message: xerrors.Localize(ctx, localizable),
			Code:    xerrors.ToGQLCode(err),
		}
	}

	i18nID := xerrors.ToI18nID(err)
	return &generated.UserError{
		Message: i18n.TranslateBundle(ctx, locales.GetBundle(), i18nID),
		Code:    xerrors.ToGQLCode(err),
	}
}
