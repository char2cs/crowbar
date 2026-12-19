package view

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/run"
)

func TestView_DanglingRun(t *testing.T) {
	start := func(run string) ledger.Record { return ledger.Record{Kind: "run.start", Run: run} }
	end := func(run string) ledger.Record { return ledger.Record{Kind: "run.end", Run: run, Outcome: "completed"} }
	cases := []struct {
		name    string
		records []ledger.Record
		wantID  string
		wantOK  bool
	}{
		{name: "no records"},
		{name: "run.start without run.end", records: []ledger.Record{start("r1")}, wantID: "r1", wantOK: true},
		{name: "ended run", records: []ledger.Record{start("r1"), end("r1")}},
		{name: "only the last run counts", records: []ledger.Record{start("r1"), end("r1"), start("r2")}, wantID: "r2", wantOK: true},
		{name: "last run ended after an interrupted one", records: []ledger.Record{start("r1"), start("r2"), end("r2")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, ok := Of(tc.records).DanglingRun()

			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantID, start.Run)
		})
	}
}

func TestView_LastRun(t *testing.T) {
	t.Run("no records", func(t *testing.T) {
		_, ok := Of(nil).LastRun()

		assert.False(t, ok)
	})

	t.Run("a run that has not ended reports no outcome", func(t *testing.T) {
		view := Of([]ledger.Record{
			{Kind: "run.start", At: minute(0), Run: "r1", Version: "v", From: intPtr(1)},
			{Kind: "step.done", Run: "r1", Step: 1, Name: "a", Outcome: "applied", Counts: count.Counts{"n": 1}},
		})

		got, ok := view.LastRun()

		require.True(t, ok)
		assert.Equal(t, run.Summary{ID: "r1", Version: "v", Start: minute(0), LayoutFrom: 1, Counts: count.Counts{"n": 1}}, got)
	})

	t.Run("the latest run wins and carries its failure", func(t *testing.T) {
		view := Of([]ledger.Record{
			{Kind: "run.start", At: minute(0), Run: "r1", From: intPtr(0)},
			{Kind: "step.done", Run: "r1", Counts: count.Counts{"n": 5}},
			{Kind: "run.end", At: minute(1), Run: "r1", To: intPtr(1), Outcome: "completed"},
			{Kind: "run.start", At: minute(2), Run: "r2", From: intPtr(1)},
			{Kind: "step.done", Run: "r2", Counts: count.Counts{"n": 2}},
			{Kind: "run.end", At: minute(3), Run: "r2", To: intPtr(1), Outcome: "failed", Error: "boom"},
		})

		got, ok := view.LastRun()

		require.True(t, ok)
		assert.Equal(t, run.Summary{
			ID: "r2", Outcome: "failed", Error: "boom",
			Start: minute(2), End: minute(3), LayoutFrom: 1, LayoutTo: 1, Counts: count.Counts{"n": 2},
		}, got)
	})
}

func minute(
	n int,
) time.Time {
	return time.Date(2026, time.October, 17, 9, 0, 0, 0, time.UTC).Add(time.Duration(n) * time.Minute)
}

func intPtr(
	v int,
) *int {
	return &v
}

func TestView_LastRunSumsStepDoneRecordsNotTheCheckpointsTheyInclude(t *testing.T) {
	view := Of([]ledger.Record{
		{Kind: "run.start", At: minute(0), Run: "r1", Version: "0.9.0", From: intPtr(0)},
		{Kind: "checkpoint", Run: "r1", Step: 2, Name: "b", Key: "k", Counts: count.Counts{"files": 2}},
		{Kind: "step.done", Run: "r1", Step: 1, Name: "a", Outcome: "applied", Counts: count.Counts{"files": 4}},
		{Kind: "step.done", Run: "r1", Step: 2, Name: "b", Outcome: "applied", Counts: count.Counts{"files": 3, "links": 1}},
		{Kind: "run.end", At: minute(6), Run: "r1", To: intPtr(1), Outcome: "completed"},
	})

	got, ok := view.LastRun()

	require.True(t, ok)
	assert.Equal(t, run.Summary{
		ID: "r1", Version: "0.9.0", Outcome: "completed", Start: minute(0), End: minute(6),
		LayoutFrom: 0, LayoutTo: 1, Counts: count.Counts{"files": 7, "links": 1},
	}, got)
	assert.True(t, view.Applied(2, "b"))
	assert.False(t, view.Applied(2, "other"), "applied is keyed by number AND name")
	assert.False(t, view.Applied(3, "b"))
}

func TestView_CompletedAtSeesOnlyRunsThatEndedCompletedAtTheLayout(t *testing.T) {
	tests := []struct {
		name    string
		records []ledger.Record
		layout  int
		want    bool
	}{
		{name: "no records", layout: 1},
		{name: "a failed run", records: []ledger.Record{{Kind: "run.end", Outcome: "failed", To: intPtr(2)}}, layout: 1},
		{name: "completed below the layout", records: []ledger.Record{{Kind: "run.end", Outcome: "completed", To: intPtr(0)}}, layout: 1},
		{name: "completed at the layout", records: []ledger.Record{{Kind: "run.end", Outcome: "completed", To: intPtr(1)}}, layout: 1, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Of(tc.records).CompletedAt(tc.layout))
		})
	}
}

func TestView_BackupInForceEndsWithACompletedRun(t *testing.T) {
	backup := ledger.Record{Kind: "backup", Run: "r1", Path: "/p"}
	completed := ledger.Record{Kind: "run.end", Run: "r1", Outcome: "completed"}

	assert.Equal(t, "/p", Of([]ledger.Record{backup}).BackupInForce().Path)
	assert.Empty(t, Of([]ledger.Record{backup, completed}).BackupInForce().Path)
	assert.Empty(t, Of(nil).BackupInForce().Path)
}
