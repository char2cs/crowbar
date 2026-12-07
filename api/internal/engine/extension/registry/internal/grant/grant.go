package grant

import "github.com/char2cs/crowbar/api/internal/domain"

type Grant struct {
	Extension  domain.ExtensionID
	Capability Capability
	State      State
	Basis      Basis
	Decision   Decision
}
