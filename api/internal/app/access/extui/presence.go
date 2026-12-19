package extui

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Presence interface {
	Display(
		id extension.ID,
	) (
		name string,
		enabled bool,
	)
	HeldAction(
		id extension.ID,
		action string,
	) bool
}
