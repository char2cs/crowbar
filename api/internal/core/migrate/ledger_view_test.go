package migrate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLedger_AppliedIgnoresOtherOutcomesAndKinds(t *testing.T) {
	view := ledgerView{records: []record{
		{Kind: "step.start", Step: 1, Name: "a"},
		{Kind: "step.fail", Step: 1, Name: "a", Outcome: "applied"},
		{Kind: "step.done", Step: 2, Name: "b", Outcome: "skipped"},
	}}

	assert.False(t, view.applied(1, "a"))
	assert.False(t, view.applied(2, "b"))
}

func TestLedger_DanglingRun(t *testing.T) {
	start := func(run string) record { return record{Kind: "run.start", Run: run} }
	end := func(run string) record { return record{Kind: "run.end", Run: run, Outcome: "completed"} }
	cases := []struct {
		name    string
		records []record
		wantID  string
		wantOK  bool
	}{
		{name: "no records"},
		{name: "run.start without run.end", records: []record{start("r1")}, wantID: "r1", wantOK: true},
		{name: "ended run", records: []record{start("r1"), end("r1")}},
		{name: "only the last run counts", records: []record{start("r1"), end("r1"), start("r2")}, wantID: "r2", wantOK: true},
		{name: "last run ended after an interrupted one", records: []record{start("r1"), start("r2"), end("r2")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, ok := ledgerView{records: tc.records}.danglingRun()

			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantID, start.Run)
		})
	}
}

func TestLedger_LastRun(t *testing.T) {
	t.Run("no records", func(t *testing.T) {
		_, ok := ledgerView{}.lastRun()

		assert.False(t, ok)
	})

	t.Run("a run that has not ended reports no outcome", func(t *testing.T) {
		view := ledgerView{records: []record{
			{Kind: "run.start", At: minute(0), Run: "r1", Version: "v", From: intPtr(1)},
			{Kind: "step.done", Run: "r1", Step: 1, Name: "a", Outcome: "applied", Counts: Counts{"n": 1}},
		}}

		got, ok := view.lastRun()

		require.True(t, ok)
		assert.Equal(t, RunSummary{ID: "r1", Version: "v", Start: minute(0), LayoutFrom: 1, Counts: Counts{"n": 1}}, got)
	})

	t.Run("the latest run wins and carries its failure", func(t *testing.T) {
		view := ledgerView{records: []record{
			{Kind: "run.start", At: minute(0), Run: "r1", From: intPtr(0)},
			{Kind: "step.done", Run: "r1", Counts: Counts{"n": 5}},
			{Kind: "run.end", At: minute(1), Run: "r1", To: intPtr(1), Outcome: "completed"},
			{Kind: "run.start", At: minute(2), Run: "r2", From: intPtr(1)},
			{Kind: "step.done", Run: "r2", Counts: Counts{"n": 2}},
			{Kind: "run.end", At: minute(3), Run: "r2", To: intPtr(1), Outcome: "failed", Error: "boom"},
		}}

		got, ok := view.lastRun()

		require.True(t, ok)
		assert.Equal(t, RunSummary{
			ID: "r2", Outcome: "failed", Error: "boom",
			Start: minute(2), End: minute(3), LayoutFrom: 1, LayoutTo: 1, Counts: Counts{"n": 2},
		}, got)
	})
}

func TestLedger_CheckpointsSumPerKeyAcrossRuns(t *testing.T) {
	view := ledgerView{records: []record{
		{Kind: "checkpoint", Run: "r1", Step: 1, Name: "one", Key: "a", Counts: Counts{"x": 1}},
		{Kind: "checkpoint", Run: "r2", Step: 1, Name: "one", Key: "a", Counts: Counts{"x": 2}},
		{Kind: "checkpoint", Run: "r2", Step: 1, Name: "one", Key: "b", Counts: Counts{"y": 5}},
		{Kind: "checkpoint", Run: "r2", Step: 2, Name: "two", Key: "a", Counts: Counts{"x": 9}},
		{Kind: "step.done", Run: "r2", Step: 1, Name: "one", Counts: Counts{"x": 100}},
	}}

	assert.Equal(t, Marks{"a": {"x": 3}, "b": {"y": 5}}, view.checkpoints(1, "one"))
	assert.Equal(t, Marks{"a": {"x": 9}}, view.checkpoints(2, "two"))
	assert.Empty(t, view.checkpoints(3, "three"))
}
