package command

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
)

type Declaration struct {
	ID         string
	Title      string
	Icon       string
	When       []string
	Keybinding string
	Opens      *open.Contribution
}
