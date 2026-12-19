package entry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

type Grant struct {
	Extension  extension.ID
	Capability capability.Permission
	State      State
	Basis      Basis
	Decision   Decision
}
