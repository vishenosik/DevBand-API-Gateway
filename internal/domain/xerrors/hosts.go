package xerrors

import "github.com/vishenosik/xerrors"

func HostValueRequiredError() error {
	return xerrors.Validation("hosts.value_required", nil)
}
