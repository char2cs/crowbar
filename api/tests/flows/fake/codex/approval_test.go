package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApprovalVerdict(t *testing.T) {
	tests := []struct {
		name       string
		answer     any
		wantStatus string
	}{
		{name: "accept", answer: map[string]any{"decision": "accept"}, wantStatus: "completed"},
		{name: "accept for the session", answer: map[string]any{"decision": "acceptForSession"}, wantStatus: "completed"},
		{name: "accept with an amendment", answer: map[string]any{"decision": map[string]any{"acceptWithExecpolicyAmendment": map[string]any{"execpolicy_amendment": []any{"curl"}}}}, wantStatus: "completed"},
		{name: "decline", answer: map[string]any{"decision": "decline"}, wantStatus: "declined"},
		{name: "cancel", answer: map[string]any{"decision": "cancel"}, wantStatus: "declined"},
		{name: "no decision", answer: map[string]any{}, wantStatus: "declined"},
		{name: "not an object", answer: "nope", wantStatus: "declined"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, "steps: [{do: tool, name: Bash, target: ls, ask: {message: run}}]\n")
			r.answer = tc.answer
			r.begin()
			ended := items(r.turn("go"), "item/completed", "commandExecution")
			require.Equal(t, tc.wantStatus, ended[0]["status"])
		})
	}
}

func TestApprovalRequestShape(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		method      string
		fixture     string
		wantMissing []string
	}{
		{
			name:    "command",
			source:  "steps: [{do: tool, name: Bash, target: 'curl x', ask: {message: net}}]\n",
			method:  "item/commandExecution/requestApproval",
			fixture: "item_commandExecution_requestApproval.json",
		},
		{
			name:        "file change",
			source:      "steps: [{do: tool, name: Edit, kind: edit, target: a.go, ask: {message: write}}]\n",
			method:      "item/fileChange/requestApproval",
			fixture:     "item_fileChange_requestApproval.json",
			wantMissing: []string{"command", "availableDecisions"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			request := find(r.turn("go"), tc.method)
			requireShape(t, "request", request.Params, fixtureParams(t, tc.fixture))
			requireAbsent(t, request.Params, tc.wantMissing)
		})
	}
}

func requireAbsent(
	t *testing.T,
	params map[string]any,
	keys []string,
) {
	t.Helper()
	for _, key := range keys {
		require.NotContains(t, params, key)
	}
}
