package main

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

	"github.com/stretchr/testify/require"
)

type hookReceiver struct {
	mutex    sync.Mutex
	routes   []string
	bodies   []string
	replies  map[string][]string
	fallback string
	status   int
	seen     chan string
}

func (r *hookReceiver) ServeHTTP(
	w http.ResponseWriter,
	req *http.Request,
) {
	raw, _ := io.ReadAll(req.Body)
	r.mutex.Lock()
	route := path.Base(req.URL.Path)
	r.routes = append(r.routes, req.URL.Path)
	r.bodies = append(r.bodies, string(raw))
	reply := r.fallback
	if queued := r.replies[route]; len(queued) > 0 {
		reply = queued[0]
		r.replies[route] = queued[1:]
	}
	r.mutex.Unlock()
	if r.seen != nil {
		r.seen <- route
	}
	if r.status != 0 {
		w.WriteHeader(r.status)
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
			receiver := &hookReceiver{fallback: tc.reply, status: tc.status}
			server := httptest.NewServer(receiver)
			defer server.Close()
			var out bytes.Buffer
			hooks := Hooks{"Stop": {{Hook: Hook{Type: "http", URL: server.URL + "/turn_stop"}}}}
			emitter := NewEmitter(hooks, NewScreen(&out))
			answer := emitter.Emit(context.Background(), "Stop", "", Payload{"a": 1})
			require.Equal(t, tc.wantBlocks, answer.BlocksStop())
			require.Equal(t, []string{"/turn_stop"}, receiver.routes)
			require.JSONEq(t, `{"a":1}`, receiver.bodies[0])
			require.True(t, strings.HasPrefix(out.String(), tc.wantNotice))
		})
	}
}

func TestEmitterEmitRoute(t *testing.T) {
	receiver := &hookReceiver{}
	server := httptest.NewServer(receiver)
	defer server.Close()
	var out bytes.Buffer
	hooks := Hooks{"PostToolUse": {{Hook: Hook{Type: "http", URL: server.URL + "/tool_post"}}}}
	emitter := NewEmitter(hooks, NewScreen(&out))
	emitter.EmitRoute(context.Background(), "tool_post", []byte("{oops"))
	emitter.EmitRoute(context.Background(), "unknown", []byte("{}"))
	require.Equal(t, []string{"/tool_post"}, receiver.routes)
	require.Equal(t, "{oops", receiver.bodies[0])
	require.Empty(t, out.String())
}

func TestEmitterReportsUnmarshalablePayload(t *testing.T) {
	var out bytes.Buffer
	emitter := NewEmitter(Hooks{}, NewScreen(&out))
	emitter.Emit(context.Background(), "Stop", "", Payload{"bad": make(chan int)})
	require.Contains(t, out.String(), "not sent")
}
