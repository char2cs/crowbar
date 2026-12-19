package grant

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (a *Approvals) Owner(
	id string,
) (
	extension extension.ID,
	err error,
) {
	extension, _, err = ParseID(id)
	return extension, err
}
