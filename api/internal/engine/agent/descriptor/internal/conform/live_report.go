package conform

import "slices"

type LiveReport struct {
	Report
	Steps []Step `json:"steps"`
}

func (r LiveReport) OK() bool {
	return r.Report.OK() && !slices.ContainsFunc(r.Steps, failed)
}

func failed(step Step) bool {
	return step.Status == StatusFail
}
