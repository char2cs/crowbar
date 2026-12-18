package halt

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func TestHalt_JSONShape(t *testing.T) {
	keys := func(h Halt) []string {
		raw, err := json.Marshal(h)
		require.NoError(t, err)
		var fields map[string]any
		require.NoError(t, json.Unmarshal(raw, &fields))
		return slices.Sorted(maps.Keys(fields))
	}

	t.Run("every field set", func(t *testing.T) {
		h := Halt{
			Reason: StepFailed, Message: "m", Step: &ident.ID{Number: 2, Name: "b"}, Phase: "pre-open",
			Layout: 1, Known: 3, Run: "r", Ledger: "l", Backup: "b",
		}

		assert.Equal(t, []string{"backup", "known", "layout", "ledger", "message", "phase", "reason", "run", "step"}, keys(h))
		raw, err := json.Marshal(h)
		require.NoError(t, err)
		assert.JSONEq(t, `{
			"reason":"step_failed","message":"m","step":{"number":2,"name":"b"},"phase":"pre-open",
			"layout":1,"known":3,"run":"r","ledger":"l","backup":"b"
		}`, string(raw))
	})

	t.Run("a refusal names no step, run, ledger or backup", func(t *testing.T) {
		h := Halt{Reason: LayoutNewer, Message: "m", Layout: 5, Known: 1}

		assert.Equal(t, []string{"known", "layout", "message", "reason"}, keys(h))
	})
}

func TestHalt_AtNamesTheStepAndItsPhase(t *testing.T) {
	h := (&Halt{Reason: StepFailed}).At(step.Step{Number: 4, Name: "d", Phase: step.PostOpen})

	assert.Equal(t, &ident.ID{Number: 4, Name: "d"}, h.Step)
	assert.Equal(t, "post-open", h.Phase)
	assert.Equal(t, h.Message, h.Error())
}
