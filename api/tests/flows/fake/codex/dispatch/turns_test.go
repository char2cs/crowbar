package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestInterruptReachesOnlyTheTurnItNames(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: hang}]\n")
	r.Begin()
	first := r.StartTurn("one")
	second := r.StartTurn("two")
	r.Call("turn/interrupt", map[string]any{"threadId": r.Thread, "turnId": first})
	require.Equal(t, first, shape.At(r.UntilCompleted().Params, "turn", "id"))
	r.Call("turn/interrupt", map[string]any{"threadId": r.Thread, "turnId": second})
	ended := r.UntilCompleted()
	require.Equal(t, second, shape.At(ended.Params, "turn", "id"))
	require.Equal(t, "interrupted", shape.At(ended.Params, "turn", "status"))
}

func TestInterruptAfterTheTurnEndedIsHarmless(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: ok}]\n")
	r.Begin()
	turnID := r.StartTurn("go")
	r.Collect()
	require.Nil(t, r.Call("turn/interrupt", map[string]any{"threadId": r.Thread, "turnId": turnID}).Error)
	require.Nil(t, r.Call("turn/interrupt", map[string]any{"threadId": r.Thread, "turnId": turnID}).Error)
}
