package xerrors

import "github.com/vishenosik/xerrors"

func TelegramChatIDRequiredError() error {
	return xerrors.Validation("telegram.chat_id_required", nil)
}

func TelegramChatTypeInvalidError() error {
	return xerrors.Validation("telegram.chat_type_invalid", nil)
}

func TelegramTitleTooLongError() error {
	return xerrors.Validation("telegram.title_too_long", nil)
}

func TelegramPurposeInvalidError() error {
	return xerrors.Validation("telegram.purpose_invalid", nil)
}

func TelegramTemplateBodyRequiredError() error {
	return xerrors.Validation("telegram.template_body_required", nil)
}

func TelegramTemplateInvalidError() error {
	return xerrors.Validation("telegram.template_invalid", nil)
}
