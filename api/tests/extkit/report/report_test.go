package report_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/report"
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
			err:         fmt.Errorf("off on: %w", install.ErrNotApplicable),
			wantSkipped: true,
			wantCount:   1,
			wantLine:    "skipped: OffOn (off on: " + install.ErrNotApplicable.Error() + ")",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var record report.Report
			require.Equal(t, tt.wantSkipped, recordSkipOf(&record, "OffOn", tt.err))
			require.Equal(t, tt.wantLine, record.Line())
			require.Len(t, record.Skipped(), tt.wantCount)
		})
	}
}

func TestReportListsEverySkippedStep(t *testing.T) {
	var record report.Report
	for _, step := range []string{"OffOn", "KillWrite"} {
		skip, _ := report.SkipOf(step, install.ErrNotApplicable)
		record.Record(skip)
	}
	require.Equal(t, []report.SkippedStep{
		{Step: "OffOn", Reason: install.ErrNotApplicable.Error()},
		{Step: "KillWrite", Reason: install.ErrNotApplicable.Error()},
	}, record.Skipped())
	require.Equal(t, "skipped: OffOn ("+install.ErrNotApplicable.Error()+"); KillWrite ("+install.ErrNotApplicable.Error()+")", record.Line())
}

func recordSkipOf(
	record *report.Report,
	step string,
	err error,
) (
	skipped bool,
) {
	skip, skipped := report.SkipOf(step, err)
	if skipped {
		record.Record(skip)
	}
	return skipped
}
