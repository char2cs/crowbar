package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCallsRouteEachAnswerToItsRequest(t *testing.T) {
	r := start(t, "steps: [{do: ask, parallel: 2, message: Bash, tool_name: Bash, tool_target: make}]\n")
	r.begin()
	r.startTurn("go")
	var requests []message
	for len(requests) < 2 {
		received := r.next()
		if received.Method == "item/commandExecution/requestApproval" {
			requests = append(requests, received)
		}
	}
	r.respond(requests[1].ID, map[string]any{"decision": "decline"})
	r.respond(requests[0].ID, map[string]any{"decision": "accept"})
	statuses := map[any]any{}
	for len(statuses) < 2 {
		received := r.next()
		if received.Method == "item/completed" {
			statuses[at(received.Params, "item", "id")] = at(received.Params, "item", "status")
		}
	}
	require.Equal(t, "completed", statuses[requests[0].Params["itemId"]])
	require.Equal(t, "declined", statuses[requests[1].Params["itemId"]])
}
