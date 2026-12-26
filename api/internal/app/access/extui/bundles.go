package extui

import (
	"os"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Bundles interface {
	Open(
		id extension.ID,
		rel string,
	) (
		*os.File,
		error,
	)
	UIDigest(
		id extension.ID,
	) (
		digest map[string]string,
		err error,
	)
}
