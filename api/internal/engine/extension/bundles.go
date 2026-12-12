package extension

import (
	"os"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (e *Extension) Open(
	id domain.ExtensionID,
	rel string,
) (
	*os.File,
	error,
) {
	return e.bundles.Open(id, rel)
}

func (e *Extension) UIDigest(
	id domain.ExtensionID,
) (
	digest map[string]string,
	err error,
) {
	return e.bundles.UIDigest(id)
}
