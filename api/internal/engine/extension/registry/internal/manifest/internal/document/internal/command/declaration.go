package command

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/open"
)

type Declaration struct {
	ID         string      `yaml:"id"`
	Title      string      `yaml:"title"`
	When       string      `yaml:"when"`
	Keybinding string      `yaml:"keybinding"`
	Opens      *open.Opens `yaml:"opens"`
}
