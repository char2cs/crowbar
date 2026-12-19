package grant

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Grant struct {
	Extension  extension.ID
	Capability Capability
	State      State
	Basis      Basis
	Decision   Decision
}
