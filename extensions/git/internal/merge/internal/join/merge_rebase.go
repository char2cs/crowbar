package join

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

func (m joiner) rebaseThenFastForward(req plan.Request) error {
	if err := m.leaver.Stoppable(req.ChildPath, "rebase", "rebase", req.ParentBranch); err != nil {
		return err
	}
	result, err := m.session.Run(req.ParentPath, "merge", "--ff-only", "--", req.ChildBranch)
	if err != nil {
		return err
	}
	return fault.Classify("merge --ff-only", result)
}
