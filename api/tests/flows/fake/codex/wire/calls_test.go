package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestCallsRouteEachAnswerToItsRequest(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: ask, parallel: 2, message: Bash, tool_name: Bash, tool_target: make}]\n")
	r.Begin()
	r.StartTurn("go")
	var requests []testkit.Message
	for len(requests) < 2 {
		received := r.Next()
		if received.Method == "item/commandExecution/requestApproval" {
			requests = append(requests, received)
		}
	}
	r.Respond(requests[1].ID, map[string]any{"decision": "decline"})
	r.Respond(requests[0].ID, map[string]any{"decision": "accept"})
	statuses := map[any]any{}
	for len(statuses) < 2 {
		received := r.Next()
		if received.Method == "item/completed" {
			statuses[shape.At(received.Params, "item", "id")] = shape.At(received.Params, "item", "status")
		}
	}
	require.Equal(t, "completed", statuses[requests[0].Params["itemId"]])
	require.Equal(t, "declined", statuses[requests[1].Params["itemId"]])
}
