package fault

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
)

const workAtRiskReason = "work-at-risk"

type WorkAtRiskError struct {
	Risks []risk.BranchRisk
}

func (e WorkAtRiskError) Total() (total risk.Risk) {
	for _, branch := range e.Risks {
		total = total.Plus(branch.Risk)
	}
	return total
}

func (e WorkAtRiskError) Error() string {
	return workAtRiskReason + " " + e.Total().Summary()
}
