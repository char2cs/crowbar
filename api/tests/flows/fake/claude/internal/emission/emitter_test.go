package emission

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"

	"github.com/stretchr/testify/require"
)

func TestEmitterEmit(t *testing.T) {
	tests := []struct {
		name       string
		reply      string
		status     int
		wantBlocks bool
		wantNotice string
	}{
		{name: "delivered", reply: `{"decision":"block","reason":"r"}`, wantBlocks: true},
		{name: "refused", reply: "no", status: http.StatusForbidden, wantNotice: "[hook Stop failed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			receiver := &testkit.HookReceiver{Fallback: tc.reply, Status: tc.status}
			server := httptest.NewServer(receiver)
			defer server.Close()
			var out bytes.Buffer
			hooks := hook.Table{"Stop": {{Hook: hook.Hook{Type: "http", URL: server.URL + "/turn_stop"}}}}
			emitter := NewEmitter(hooks, terminal.NewScreen(&out))
			answer := emitter.Emit(context.Background(), "Stop", "", payload.Payload{"a": 1})
			require.Equal(t, tc.wantBlocks, answer.BlocksStop())
			require.Equal(t, []string{"/turn_stop"}, receiver.Routes)
			require.JSONEq(t, `{"a":1}`, receiver.Bodies[0])
			require.True(t, strings.HasPrefix(out.String(), tc.wantNotice))
		})
	}
}

func TestEmitterEmitRoute(t *testing.T) {
	receiver := &testkit.HookReceiver{}
	server := httptest.NewServer(receiver)
	defer server.Close()
	var out bytes.Buffer
	hooks := hook.Table{"PostToolUse": {{Hook: hook.Hook{Type: "http", URL: server.URL + "/tool_post"}}}}
	emitter := NewEmitter(hooks, terminal.NewScreen(&out))
	emitter.EmitRoute(context.Background(), "tool_post", []byte("{oops"))
	emitter.EmitRoute(context.Background(), "unknown", []byte("{}"))
	require.Equal(t, []string{"/tool_post"}, receiver.Routes)
	require.Equal(t, "{oops", receiver.Bodies[0])
	require.Empty(t, out.String())
}

func TestEmitterRouteStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int
		route  string
		want   int
	}{
		{name: "accepted", route: "tool_post", want: http.StatusOK},
		{name: "refused", status: http.StatusUnprocessableEntity, route: "tool_post", want: http.StatusUnprocessableEntity},
		{name: "unrouted", route: "unknown", want: http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(&testkit.HookReceiver{Status: tc.status})
			defer server.Close()
			hooks := hook.Table{"PostToolUse": {{Hook: hook.Hook{Type: "http", URL: server.URL + "/tool_post"}}}}
			emitter := NewEmitter(hooks, terminal.NewScreen(&bytes.Buffer{}))
			require.Equal(t, tc.want, emitter.RouteStatus(context.Background(), tc.route, []byte("{}")))
		})
	}
}

func TestEmitterRouteStatusIsZeroWhenTheHookCannotBeReached(t *testing.T) {
	hooks := hook.Table{"PostToolUse": {{Hook: hook.Hook{Type: "http", URL: "http://127.0.0.1:1/tool_post"}}}}
	emitter := NewEmitter(hooks, terminal.NewScreen(&bytes.Buffer{}))
	require.Zero(t, emitter.RouteStatus(context.Background(), "tool_post", []byte("{}")))
}

func TestEmitterReportsUnmarshalablePayload(t *testing.T) {
	var out bytes.Buffer
	emitter := NewEmitter(hook.Table{}, terminal.NewScreen(&out))
	emitter.Emit(context.Background(), "Stop", "", payload.Payload{"bad": make(chan int)})
	require.Contains(t, out.String(), "not sent")
}
