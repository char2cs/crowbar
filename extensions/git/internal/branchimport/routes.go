package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const remoteBranchesAction = "git.remote-branches"

func (s *Service) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		detachAction:         s.Detach,
		remoteBranchesAction: s.RemoteBranches,
	}
}
