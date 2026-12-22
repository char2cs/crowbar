package live

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

type Result struct {
	report.Summary
	Steps []step.Outcome `json:"steps"`
}

func (r Result) OK() bool {
	return r.Summary.OK() && !slices.ContainsFunc(r.Steps, failed)
}

func failed(stepValue step.Outcome) bool {
	return stepValue.Status == step.StatusFail
}
