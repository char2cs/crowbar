package entry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
)

type Grant struct {
	Extension  extension.ID
	Capability ask.Permission
	State      State
	Basis      Basis
	Decision   Decision
}
