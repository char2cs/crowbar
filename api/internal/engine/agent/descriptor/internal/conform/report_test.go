package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestReport_OnlyAnErrorBlocksTheDescriptor(t *testing.T) {
	cases := map[string]struct {
		findings []conform.Finding
		ok       bool
	}{
		"no findings":      {nil, true},
		"a warning":        {[]conform.Finding{{Severity: conform.SeverityWarning}}, true},
		"an error":         {[]conform.Finding{{Severity: conform.SeverityError}}, false},
		"warning an error": {[]conform.Finding{{Severity: conform.SeverityWarning}, {Severity: conform.SeverityError}}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.ok, conform.Report{Findings: tc.findings}.OK())
		})
	}
}
