package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

func TestReport_OnlyAnErrorBlocksTheDescriptor(t *testing.T) {
	cases := map[string]struct {
		findings []report.Finding
		ok       bool
	}{
		"no findings":      {nil, true},
		"a warning":        {[]report.Finding{{Severity: report.SeverityWarning}}, true},
		"an error":         {[]report.Finding{{Severity: report.SeverityError}}, false},
		"warning an error": {[]report.Finding{{Severity: report.SeverityWarning}, {Severity: report.SeverityError}}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.ok, report.Summary{Findings: tc.findings}.OK())
		})
	}
}
