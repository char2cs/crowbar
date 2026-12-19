package contribution

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Package interface {
	Manifest(
		id extension.ID,
	) (
		[]byte,
		error,
	)
	File(
		id extension.ID,
		name string,
	) (
		[]byte,
		error,
	)
}
