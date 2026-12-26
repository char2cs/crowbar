package live_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestResult_AFailedStepOrAStaticErrorBlocksIt(t *testing.T) {
	blocking := report.Summary{Findings: []report.Finding{{Severity: report.SeverityError}}}
	cases := map[string]struct {
		report live.Result
		ok     bool
	}{
		"nothing":           {live.Result{}, true},
		"passing and skips": {live.Result{Steps: []step.Outcome{{Status: step.StatusPass}, {Status: step.StatusWarn}, {Status: step.StatusSkip}}}, true},
		"a failed step":     {live.Result{Steps: []step.Outcome{{Status: step.StatusPass}, {Status: step.StatusFail}}}, false},
		"a static error":    {live.Result{Summary: blocking}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.ok, tc.report.OK())
		})
	}
}
