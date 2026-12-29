package report

import (
	"slices"
)

type Summary struct {
	ID       string    `json:"id"`
	Source   string    `json:"source,omitempty"`
	Findings []Finding `json:"findings"`
	FellBack bool      `json:"fellBack,omitempty"`
	Custom   bool      `json:"custom"`
}

func (r Summary) OK() bool {
	return !slices.ContainsFunc(r.Findings, isError)
}

func isError(finding Finding) bool {
	return finding.Severity == SeverityError
}
