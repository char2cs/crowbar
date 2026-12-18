package permission

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SelectionCatalog interface {
	Models(
		d *spawn.AliasDescriptor,
	) []string
	Efforts(
		d *spawn.AliasDescriptor,
		model string,
	) []string
}
