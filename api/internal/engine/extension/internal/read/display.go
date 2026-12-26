package read

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

type Display interface {
	Display(
		id extension.ID,
	) (
		name string,
		enabled bool,
	)
	Local() local.Local
}
