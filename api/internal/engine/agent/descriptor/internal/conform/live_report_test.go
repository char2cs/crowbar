package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestLiveReport_AFailedStepOrAStaticErrorBlocksIt(t *testing.T) {
	blocking := conform.Report{Findings: []conform.Finding{{Severity: conform.SeverityError}}}
	cases := map[string]struct {
		report conform.LiveReport
		ok     bool
	}{
		"nothing":           {conform.LiveReport{}, true},
		"passing and skips": {conform.LiveReport{Steps: []conform.Step{{Status: conform.StatusPass}, {Status: conform.StatusWarn}, {Status: conform.StatusSkip}}}, true},
		"a failed step":     {conform.LiveReport{Steps: []conform.Step{{Status: conform.StatusPass}, {Status: conform.StatusFail}}}, false},
		"a static error":    {conform.LiveReport{Report: blocking}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.ok, tc.report.OK())
		})
	}
}
