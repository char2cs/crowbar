package entry

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

type Grant struct {
	Extension  domain.ExtensionID
	Capability capability.Permission
	State      State
	Basis      Basis
	Decision   Decision
}
