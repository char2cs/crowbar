package protocol_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

const (
	apidriverLostCode     = -32600
	apidriverLostOnResume = "no rollout found for thread id t-dead"
	apidriverLostOnTurn   = "thread not found: t-1"
	apidriverThreadStart  = `{"thread":{"id":"t-1"}}`
	apidriverCwd          = "/work"
	apidriverPrompt       = "prompt"
)

type apidriverOrigins struct {
	open   int
	claims int
	ids    []string
}

func (o *apidriverOrigins) claim() func(string) {
	o.open++
	o.claims++
	return func(id string) {
		o.open--
		if id != "" {
			o.ids = append(o.ids, id)
		}
	}
}

type apidriverEstablishCase struct {
	name     string
	script   []apidriverScriptedCall
	values   map[string]string
	wantID   string
	wantSeen []string
}

type apidriverRefusalCase struct {
	name    string
	refusal apidriverScriptedCall
	lost    bool
}

func establishApidriverAtSpawn(
	t *testing.T,
	drv *protocol.ApidriverDriver,
) {
	t.Helper()
	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{
		"session_id": "", "cwd": apidriverCwd, "context": "what came before",
		"permission.sandbox": "workspace-write", "permission.approvalPolicy": "on-request",
	})
	require.NoError(t, err)
}

func assertApidriverEstablish(
	t *testing.T,
	tc apidriverEstablishCase,
) {
	t.Helper()
	stdio, seen := scriptedApidriverServer(t, tc.script)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	out, err := drv.EstablishSession(t.Context(), apidriverPrompt, tc.values)

	require.NoError(t, err)
	assert.Equal(t, tc.wantID, out["session_id"])
	for _, want := range tc.wantSeen {
		assert.Contains(t, (*seen)[0], want)
	}
}

func TestApidriverEstablishSession_RunsTheDeclaredPath(t *testing.T) {
	tests := []apidriverEstablishCase{
		{
			name:   "no known session runs fresh and captures the new id",
			script: []apidriverScriptedCall{{method: "thread/start", result: `{"thread":{"id":"t-123"}}`}},
			values: map[string]string{
				"session_id": "", "cwd": "/work",
				"permission.sandbox": "workspace-write", "permission.approvalPolicy": "on-request",
			},
			wantID:   "t-123",
			wantSeen: []string{`"cwd":"/work"`, `"sandbox":"workspace-write"`, `"approvalPolicy":"on-request"`},
		},
		{
			name:     "a fresh thread opens with the handed-off conversation",
			script:   []apidriverScriptedCall{{method: "thread/start", result: `{"thread":{"id":"t-123"}}`}},
			values:   map[string]string{"session_id": "", "cwd": "/work", "context": "Claude said: I like turtles"},
			wantID:   "t-123",
			wantSeen: []string{`"developerInstructions":"Claude said: I like turtles"`},
		},
		{
			name:     "a known session resumes and keeps its id",
			script:   []apidriverScriptedCall{{method: "thread/resume", result: `{"thread":{"id":"known-1"}}`}},
			values:   map[string]string{"session_id": "known-1", "cwd": "/work"},
			wantID:   "known-1",
			wantSeen: []string{`"threadId":"known-1"`},
		},
		{
			name:   "a resume carries the current permission level",
			script: []apidriverScriptedCall{{method: "thread/resume", result: `{"thread":{"id":"known-1"}}`}},
			values: map[string]string{
				"session_id": "known-1", "cwd": "/work",
				"permission.sandbox": "danger-full-access", "permission.approvalPolicy": "never",
			},
			wantID:   "known-1",
			wantSeen: []string{`"excludeTurns":true`, `"sandbox":"danger-full-access"`, `"approvalPolicy":"never"`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverEstablish(t, tc) })
	}
}

func TestApidriverEstablishSession_AnEstablishedConnectionIsNotEstablishedTwice(t *testing.T) {
	for _, secondID := range []string{"t-1", ""} {
		t.Run("second session id "+secondID, func(t *testing.T) {
			stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{{method: "thread/start", result: apidriverThreadStart}})
			origins := &apidriverOrigins{}
			drv := startApidriver(t, loadApidriverCodex(t), stdio, origins.claim)
			_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": "", "cwd": apidriverCwd})
			require.NoError(t, err)

			out, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": secondID, "cwd": apidriverCwd})

			require.NoError(t, err)
			assert.Equal(t, "t-1", out["session_id"])
			assert.Len(t, *seen, 1, "only the first EstablishSession reaches the wire")
			assert.Equal(t, 1, origins.claims, "a connection that produces no session claims nothing")
			assert.Equal(t, []string{"t-1"}, origins.ids)
			assert.Zero(t, origins.open)
		})
	}
}

func TestApidriverEstablishSession_ReportsTheSessionItEntered(t *testing.T) {
	tests := []struct {
		name   string
		script apidriverScriptedCall
		id     string
		want   string
	}{
		{name: "fresh", script: apidriverScriptedCall{method: "thread/start", result: `{"thread":{"id":"t-minted"}}`}, want: "t-minted"},
		{name: "resume", script: apidriverScriptedCall{method: "thread/resume", result: `{"thread":{"id":"known-1"}}`}, id: "known-1", want: "known-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stdio, _ := scriptedApidriverServer(t, []apidriverScriptedCall{tc.script})
			origins := &apidriverOrigins{}
			drv := startApidriver(t, loadApidriverCodex(t), stdio, origins.claim)

			_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": tc.id, "cwd": apidriverCwd})

			require.NoError(t, err)
			assert.Equal(t, []string{tc.want}, origins.ids)
			assert.Zero(t, origins.open, "the claim is closed")
		})
	}
}

func TestApidriverEstablishSession_UndeclaredEventIsRefused(t *testing.T) {
	stdio, _ := scriptedApidriverServer(t, nil)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	_, err := drv.EstablishSession(t.Context(), "no-such-event", nil)

	require.ErrorContains(t, err, "does not declare event")
}

func assertApidriverCodexRefusal(
	t *testing.T,
	tc apidriverRefusalCase,
) {
	t.Helper()
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{tc.refusal})
	origins := &apidriverOrigins{}
	drv := startApidriver(t, loadApidriverCodex(t), stdio, origins.claim)

	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": "t-dead", "cwd": apidriverCwd})

	require.Error(t, err)
	assert.Equal(t, tc.lost, errors.Is(err, protocol.ErrApidriverSessionLost))
	assert.Len(t, *seen, 1, "no thread/start follows the refusal")
	assert.Empty(t, origins.ids, "the refused id reports nothing")
	assert.Zero(t, origins.open, "the failed claim is closed")
}

func TestApidriverEstablishSession_ARefusalIsALostSessionOnlyWithTheDeclaredCodeAndLine(t *testing.T) {
	tests := []apidriverRefusalCase{
		{name: "the declared code and line", refusal: apidriverScriptedCall{method: "thread/resume", errCode: apidriverLostCode, errMessage: apidriverLostOnResume}, lost: true},
		{name: "another error under the code", refusal: apidriverScriptedCall{method: "thread/resume", errCode: apidriverLostCode, errMessage: "Invalid request: missing field `cwd`"}},
		{name: "the line under another code", refusal: apidriverScriptedCall{method: "thread/resume", errCode: -32603, errMessage: apidriverLostOnResume}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverCodexRefusal(t, tc) })
	}
}

func assertApidriverGatewayRefusal(
	t *testing.T,
	tc apidriverRefusalCase,
) {
	t.Helper()
	d := loadApidriverHermes(t)
	d.Runtime.API.Handshake.Notify = "ready"
	stdio, _ := scriptedApidriverServer(t, []apidriverScriptedCall{tc.refusal})
	drv := startApidriver(t, d, stdio, nil)

	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": "s-1"})

	require.Error(t, err)
	assert.Equal(t, tc.lost, errors.Is(err, protocol.ErrApidriverSessionLost), err.Error())
}

func TestApidriverEstablishSession_TheShippedGatewayRefusalIsALostSession(t *testing.T) {
	tests := []apidriverRefusalCase{
		{name: "the pinned-block refusal", refusal: apidriverScriptedCall{method: "session.resume", errCode: 4001, errMessage: "acp_mcp_policy_conflict"}, lost: true},
		{name: "another error, same code", refusal: apidriverScriptedCall{method: "session.resume", errCode: 4001, errMessage: "invalid params"}},
		{name: "the reason, another code", refusal: apidriverScriptedCall{method: "session.resume", errCode: -32603, errMessage: "acp_mcp_policy_conflict"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverGatewayRefusal(t, tc) })
	}
}
