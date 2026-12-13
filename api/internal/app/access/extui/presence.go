package extui

import "github.com/char2cs/crowbar/api/internal/domain"

type Presence interface {
	Display(
		id domain.ExtensionID,
	) (
		name string,
		enabled bool,
	)
	HeldAction(
		id domain.ExtensionID,
		action string,
	) bool
}
