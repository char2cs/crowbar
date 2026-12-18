package emission

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"

	"github.com/stretchr/testify/require"
)

type HookReceiver struct {
	Mutex    sync.Mutex
	Routes   []string
	Bodies   []string
	Replies  map[string][]string
	fallback string
	Status   int
	Seen     chan string
}

func (r *HookReceiver) ServeHTTP(
	w http.ResponseWriter,
	req *http.Request,
) {
	raw, _ := io.ReadAll(req.Body)
	r.Mutex.Lock()
	route := path.Base(req.URL.Path)
	r.Routes = append(r.Routes, req.URL.Path)
	r.Bodies = append(r.Bodies, string(raw))
	reply := r.fallback
	if queued := r.Replies[route]; len(queued) > 0 {
		reply = queued[0]
		r.Replies[route] = queued[1:]
	}
	r.Mutex.Unlock()
	if r.Seen != nil {
		r.Seen <- route
	}
	if r.Status != 0 {
		w.WriteHeader(r.Status)
	}
	_, _ = w.Write([]byte(reply))
}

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
			receiver := &HookReceiver{fallback: tc.reply, Status: tc.status}
			server := httptest.NewServer(receiver)
			defer server.Close()
			var out bytes.Buffer
			hooks := hook.Hooks{"Stop": {{Hook: hook.Hook{Type: "http", URL: server.URL + "/turn_stop"}}}}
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
	receiver := &HookReceiver{}
	server := httptest.NewServer(receiver)
	defer server.Close()
	var out bytes.Buffer
	hooks := hook.Hooks{"PostToolUse": {{Hook: hook.Hook{Type: "http", URL: server.URL + "/tool_post"}}}}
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
			server := httptest.NewServer(&HookReceiver{Status: tc.status})
			defer server.Close()
			hooks := hook.Hooks{"PostToolUse": {{Hook: hook.Hook{Type: "http", URL: server.URL + "/tool_post"}}}}
			emitter := NewEmitter(hooks, terminal.NewScreen(&bytes.Buffer{}))
			require.Equal(t, tc.want, emitter.RouteStatus(context.Background(), tc.route, []byte("{}")))
		})
	}
}

func TestEmitterRouteStatusIsZeroWhenTheHookCannotBeReached(t *testing.T) {
	hooks := hook.Hooks{"PostToolUse": {{Hook: hook.Hook{Type: "http", URL: "http://127.0.0.1:1/tool_post"}}}}
	emitter := NewEmitter(hooks, terminal.NewScreen(&bytes.Buffer{}))
	require.Zero(t, emitter.RouteStatus(context.Background(), "tool_post", []byte("{}")))
}

func TestEmitterReportsUnmarshalablePayload(t *testing.T) {
	var out bytes.Buffer
	emitter := NewEmitter(hook.Hooks{}, terminal.NewScreen(&out))
	emitter.Emit(context.Background(), "Stop", "", payload.Payload{"bad": make(chan int)})
	require.Contains(t, out.String(), "not sent")
}
