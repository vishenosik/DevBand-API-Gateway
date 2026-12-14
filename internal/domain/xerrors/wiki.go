package xerrors

import "github.com/vishenosik/xerrors"

func WikiTitleRequiredError() error {
	return xerrors.Validation("wiki.title_required", nil)
}

func WikiTitleTooLongError() error {
	return xerrors.Validation("wiki.title_too_long", nil)
}

func WikiContentInvalidError() error {
	return xerrors.Validation("wiki.content_invalid", nil)
}

func WikiParentCycleError() error {
	return xerrors.Validation("wiki.parent_cycle", nil)
}
