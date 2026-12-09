package discard

const workAtRiskReason = "work-at-risk"

type WorkAtRiskError struct {
	Risks []BranchRisk
}

func (e WorkAtRiskError) Total() (total Risk) {
	for _, branch := range e.Risks {
		total = total.Plus(branch.Risk)
	}
	return total
}

func (e WorkAtRiskError) Error() string {
	return workAtRiskReason + " " + e.Total().Summary()
}
