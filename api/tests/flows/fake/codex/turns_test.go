package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInterruptReachesOnlyTheTurnItNames(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	r.begin()
	first := r.startTurn("one")
	second := r.startTurn("two")
	r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": first})
	require.Equal(t, first, at(r.untilCompleted().Params, "turn", "id"))
	r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": second})
	ended := r.untilCompleted()
	require.Equal(t, second, at(ended.Params, "turn", "id"))
	require.Equal(t, "interrupted", at(ended.Params, "turn", "status"))
}

func TestInterruptAfterTheTurnEndedIsHarmless(t *testing.T) {
	r := start(t, "steps: [{do: text, text: ok}]\n")
	r.begin()
	turnID := r.startTurn("go")
	r.collect()
	require.Nil(t, r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": turnID}).Error)
	require.Nil(t, r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": turnID}).Error)
}
