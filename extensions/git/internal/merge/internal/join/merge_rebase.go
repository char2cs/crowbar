package join

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

func (m *Merger) rebaseThenFastForward(req plan.Request) error {
	if err := m.Stoppable(req.ChildPath, "rebase", "rebase", req.ParentBranch); err != nil {
		return err
	}
	result, err := m.Run(req.ParentPath, "merge", "--ff-only", "--", req.ChildBranch)
	if err != nil {
		return err
	}
	return fault.Classify("merge --ff-only", result)
}
