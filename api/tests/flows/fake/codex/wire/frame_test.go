package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestFrameRefusesParamsOfTheWrongShape(t *testing.T) {
	methods := []string{"thread/start", "thread/resume", "turn/start", "turn/interrupt", "thread/compact/start"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			r := testkit.Start(t, "steps: [{do: hang}]\n")
			reply := r.Call(method, "oops")
			require.EqualValues(t, -32602, reply.Error["code"])
			require.Empty(t, reply.Result)
		})
	}
}

func TestFrameWithoutParamsIsServed(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: hang}]\n")
	r.Write(`{"jsonrpc":"2.0","id":"bare","method":"thread/start"}`)
	reply := r.Next()
	require.Equal(t, `"bare"`, string(reply.ID))
	require.NotEmpty(t, reply.Result["thread"])
}
