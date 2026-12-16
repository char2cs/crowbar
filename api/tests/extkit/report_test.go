package extkit_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestReportRecord(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name        string
		err         error
		wantSkipped bool
		wantFailure error
		wantLine    string
	}{
		{name: "a passing step", wantLine: ""},
		{name: "a failing step", err: boom, wantFailure: boom, wantLine: ""},
		{
			name:        "a step not applicable to a bundled subject",
			err:         fmt.Errorf("off on: %w", extkit.ErrNotApplicable),
			wantSkipped: true,
			wantLine:    "skipped: OffOn (off on: " + extkit.ErrNotApplicable.Error() + ")",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var report extkit.Report
			skipped, failure := report.Record("OffOn", tt.err)
			require.Equal(t, tt.wantSkipped, skipped)
			require.ErrorIs(t, failure, tt.wantFailure)
			require.Equal(t, tt.wantLine, report.Line())
			require.Len(t, report.Skipped(), map[bool]int{true: 1, false: 0}[tt.wantSkipped])
		})
	}
}

func TestReportListsEverySkippedStep(t *testing.T) {
	var report extkit.Report
	_, _ = report.Record("OffOn", extkit.ErrNotApplicable)
	_, _ = report.Record("KillWrite", extkit.ErrNotApplicable)
	require.Equal(t, []extkit.SkippedStep{
		{Step: "OffOn", Reason: extkit.ErrNotApplicable.Error()},
		{Step: "KillWrite", Reason: extkit.ErrNotApplicable.Error()},
	}, report.Skipped())
	require.Equal(t, "skipped: OffOn ("+extkit.ErrNotApplicable.Error()+"); KillWrite ("+extkit.ErrNotApplicable.Error()+")", report.Line())
}
