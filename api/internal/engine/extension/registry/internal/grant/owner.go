package grant

import "github.com/char2cs/crowbar/api/internal/domain"

func (a *Approvals) Owner(
	id string,
) (
	extension domain.ExtensionID,
	err error,
) {
	extension, _, err = ParseID(id)
	return extension, err
}
