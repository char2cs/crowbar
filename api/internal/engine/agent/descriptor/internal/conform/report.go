package conform

import "slices"

type Report struct {
	ID       string    `json:"id"`
	Source   string    `json:"source,omitempty"`
	Findings []Finding `json:"findings"`
	FellBack bool      `json:"fellBack,omitempty"`
}

func (r Report) OK() bool {
	return !slices.ContainsFunc(r.Findings, isError)
}

func isError(finding Finding) bool {
	return finding.Severity == SeverityError
}
