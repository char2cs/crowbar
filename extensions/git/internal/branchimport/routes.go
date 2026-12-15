package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

const remoteBranchesAction = "git.remote-branches"

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{
		detachAction:         s.Detach,
		remoteBranchesAction: s.RemoteBranches,
	}
}
