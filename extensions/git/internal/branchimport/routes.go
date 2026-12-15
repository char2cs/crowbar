package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

const (
	ActionDetach         = detachAction
	ActionRemoteBranches = "git.remote-branches"
)

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{
		ActionDetach:         s.Detach,
		ActionRemoteBranches: s.RemoteBranches,
	}
}
