package permission

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	stateRevoked       = "revoked"
	stateNeedsApproval = "needs-approval"
)

func viewOf(
	grant registry.Grant,
) model.GrantView {
	return model.GrantView{
		Extension:  grant.Extension.String(),
		Capability: string(grant.Capability),
		State:      stateOf(grant),
		Basis:      string(grant.Basis),
		Client:     grant.Decision.Client,
		DecidedAt:  grant.Decision.At,
	}
}

func stateOf(
	grant registry.Grant,
) string {
	if string(grant.State) == stateRevoked {
		return stateNeedsApproval
	}
	return string(grant.State)
}
