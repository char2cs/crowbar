package ext

import (
	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Files interface {
	File(
		id extension.ID,
		rel string,
	) (
		extui.File,
		error,
	)
}
