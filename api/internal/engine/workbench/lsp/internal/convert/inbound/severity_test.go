package inbound_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
)

func TestSeverityFromLSPNamesEachSeverity(t *testing.T) {
	cases := []struct {
		name     string
		severity int
		want     string
	}{
		{name: "error", severity: 1, want: "error"},
		{name: "warning", severity: 2, want: "warning"},
		{name: "information", severity: 3, want: "info"},
		{name: "hint", severity: 4, want: "hint"},
		{name: "zero falls back to error", severity: 0, want: "error"},
		{name: "unknown falls back to error", severity: 99, want: "error"},
		{name: "negative falls back to error", severity: -1, want: "error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, inbound.SeverityFromLSP(tc.severity))
		})
	}
}
