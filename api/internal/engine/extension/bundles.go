package extension

import (
	"os"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (e *Extension) Open(
	id extension.ID,
	rel string,
) (
	*os.File,
	error,
) {
	return e.bundles.Open(id, rel)
}

func (e *Extension) UIDigest(
	id extension.ID,
) (
	digest map[string]string,
	err error,
) {
	return e.bundles.UIDigest(id)
}
