package ext

import (
	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Files interface {
	File(
		id domain.ExtensionID,
		rel string,
	) (
		extui.File,
		error,
	)
}
