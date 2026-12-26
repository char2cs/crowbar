package permission

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type Levels interface {
	Available(
		d *spawn.AliasDescriptor,
	) []string

	Resolve(
		available []string,
		desired string,
	) string
}
