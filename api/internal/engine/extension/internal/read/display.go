package read

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

type Display interface {
	Display(
		id domain.ExtensionID,
	) (
		name string,
		enabled bool,
	)
	Local() local.Local
}
