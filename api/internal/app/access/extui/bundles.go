package extui

import (
	"os"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Bundles interface {
	Open(
		id domain.ExtensionID,
		rel string,
	) (
		*os.File,
		error,
	)
	UIDigest(
		id domain.ExtensionID,
	) (
		digest map[string]string,
		err error,
	)
}
