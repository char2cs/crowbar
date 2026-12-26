package ext

import (
	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Files interface {
	File(
		id extension.ID,
		rel string,
	) (
		extuiview.File,
		error,
	)
}
