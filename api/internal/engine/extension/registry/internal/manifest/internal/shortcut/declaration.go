package shortcut

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"

type Declaration struct {
	When visibility.List `yaml:"when"`
	Show []string        `yaml:"show"`
}
