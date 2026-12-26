package outcome

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

func TestView_AppliedIgnoresOtherOutcomesAndKinds(t *testing.T) {
	view := Of([]ledger.Record{
		{Kind: "step.start", Step: 1, Name: "a"},
		{Kind: "step.fail", Step: 1, Name: "a", Outcome: "applied"},
		{Kind: "step.done", Step: 2, Name: "b", Outcome: "skipped"},
	})

	assert.False(t, view.Applied(1, "a"))
	assert.False(t, view.Applied(2, "b"))
}

func TestView_EndedLeavesTheOriginalUntouched(t *testing.T) {
	start := ledger.Record{Kind: "run.start", Run: "r1"}
	view := Of([]ledger.Record{start})

	ended := view.Ended(ledger.Record{Kind: "run.end", Run: "r1", Outcome: "completed"})

	_, dangling := view.DanglingRun()
	_, endedDangling := ended.DanglingRun()
	assert.True(t, dangling)
	assert.False(t, endedDangling)
	assert.False(t, view.DoneIn("r1", 1))
}
