package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFrameRefusesParamsOfTheWrongShape(t *testing.T) {
	methods := []string{"thread/start", "thread/resume", "turn/start", "turn/interrupt", "thread/compact/start"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			r := start(t, "steps: [{do: hang}]\n")
			reply := r.call(method, "oops")
			require.EqualValues(t, -32602, reply.Error["code"])
			require.Empty(t, reply.Result)
		})
	}
}

func TestFrameWithoutParamsIsServed(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	r.write(`{"jsonrpc":"2.0","id":"bare","method":"thread/start"}`)
	reply := r.next()
	require.Equal(t, `"bare"`, string(reply.ID))
	require.NotEmpty(t, reply.Result["thread"])
}
