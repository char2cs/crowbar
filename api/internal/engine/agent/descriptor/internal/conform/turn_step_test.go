package conform_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

const shortTurn = 500 * time.Millisecond

func TestTurnStep_ATurnIsSkippedUnlessRequested(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy"})

	step := stepNamed(t, report, "turn")

	assert.Equal(t, conform.StatusSkip, step.Status)
	assert.Contains(t, step.Detail, "--turn")
}

func TestTurnStep_ATurnThatReportsTurnStopPasses(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", turn: true})

	step := stepNamed(t, report, "turn")

	assert.Equal(t, conform.StatusPass, step.Status)
	assert.Positive(t, step.Elapsed)
}

func TestTurnStep_ATurnThatNeverReportsTurnStopFailsAtTheTimeout(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "turn_hooks_missing", turn: true, turnWindow: shortTurn})

	step := stepNamed(t, report, "turn")

	assert.Equal(t, conform.StatusFail, step.Status)
	assert.Contains(t, step.Detail, "no turn_stop within 500ms")
	assert.False(t, report.OK())
}
