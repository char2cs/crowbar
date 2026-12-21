package declaration

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
)

type Command struct {
	ID         string        `yaml:"id"`
	Title      string        `yaml:"title"`
	When       string        `yaml:"when"`
	Keybinding string        `yaml:"keybinding"`
	Opens      *open.Targets `yaml:"opens"`
}
