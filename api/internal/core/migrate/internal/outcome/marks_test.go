package outcome

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestView_CheckpointsSumPerKeyAcrossRuns(t *testing.T) {
	view := Of([]ledger.Record{
		{Kind: "checkpoint", Run: "r1", Step: 1, Name: "one", Key: "a", Counts: tally.Counts{"x": 1}},
		{Kind: "checkpoint", Run: "r2", Step: 1, Name: "one", Key: "a", Counts: tally.Counts{"x": 2}},
		{Kind: "checkpoint", Run: "r2", Step: 1, Name: "one", Key: "b", Counts: tally.Counts{"y": 5}},
		{Kind: "checkpoint", Run: "r2", Step: 2, Name: "two", Key: "a", Counts: tally.Counts{"x": 9}},
		{Kind: "step.done", Run: "r2", Step: 1, Name: "one", Counts: tally.Counts{"x": 100}},
	})

	assert.Equal(t, tally.Marks{"a": {"x": 3}, "b": {"y": 5}}, view.Checkpoints(1, "one"))
	assert.Equal(t, tally.Marks{"a": {"x": 9}}, view.Checkpoints(2, "two"))
	assert.Empty(t, view.Checkpoints(3, "three"))
}

func TestView_NotesAndSettled(t *testing.T) {
	view := Of([]ledger.Record{
		{Kind: "checkpoint", Step: 1, Name: "one", Key: "a"},
		{Kind: "note", Step: 1, Name: "one", Key: "n", Detail: "d", Counts: tally.Counts{"x": 1}},
		{Kind: "step.done", Step: 1, Name: "one", Outcome: "applied"},
		{Kind: "checkpoint", Step: 1, Name: "one", Key: "later"},
	})

	assert.Equal(t, map[string]tally.Note{"n": {Detail: "d", Counts: tally.Counts{"x": 1}}}, view.Notes(1, "one"))
	assert.Equal(t, map[string]bool{"a": true}, view.Settled(1, "one"))
	assert.Empty(t, view.Notes(2, "two"))
}
