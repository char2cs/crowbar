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
		wantCount   int
		wantLine    string
	}{
		{name: "a passing step", wantLine: ""},
		{name: "a failing step", err: boom, wantLine: ""},
		{
			name:        "a step not applicable to a bundled subject",
			err:         fmt.Errorf("off on: %w", extkit.ErrNotApplicable),
			wantSkipped: true,
			wantCount:   1,
			wantLine:    "skipped: OffOn (off on: " + extkit.ErrNotApplicable.Error() + ")",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var report extkit.Report
			require.Equal(t, tt.wantSkipped, recordSkipOf(&report, "OffOn", tt.err))
			require.Equal(t, tt.wantLine, report.Line())
			require.Len(t, report.Skipped(), tt.wantCount)
		})
	}
}

func TestReportListsEverySkippedStep(t *testing.T) {
	var report extkit.Report
	for _, step := range []string{"OffOn", "KillWrite"} {
		skip, _ := extkit.SkipOf(step, extkit.ErrNotApplicable)
		report.Record(skip)
	}
	require.Equal(t, []extkit.SkippedStep{
		{Step: "OffOn", Reason: extkit.ErrNotApplicable.Error()},
		{Step: "KillWrite", Reason: extkit.ErrNotApplicable.Error()},
	}, report.Skipped())
	require.Equal(t, "skipped: OffOn ("+extkit.ErrNotApplicable.Error()+"); KillWrite ("+extkit.ErrNotApplicable.Error()+")", report.Line())
}

func recordSkipOf(
	report *extkit.Report,
	step string,
	err error,
) (
	skipped bool,
) {
	skip, skipped := extkit.SkipOf(step, err)
	if skipped {
		report.Record(skip)
	}
	return skipped
}
