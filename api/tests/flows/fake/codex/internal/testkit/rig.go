package testkit

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"
)

const (
	frameBuffer = 4096
	frameLimit  = 1 << 22
	idAlphabet  = "abcdefghijklmnopqrstuvwxyz"
	waitLimit   = 10 * time.Second
	methodTurn  = "turn/completed"
)

type Rig struct {
	t        *testing.T
	Input    *io.PipeWriter
	frames   chan Message
	done     chan error
	Pauses   *PauseLog
	Sessions port.Sessions
	Decision string
	Answer   any
	backlog  []Message
	lastID   int
	Thread   string
}

func Start(
	t *testing.T,
	source string,
) *Rig {
	t.Helper()
	plan, err := fake.Parse([]byte(source))
	require.NoError(t, err)
	return StartPlan(t, plan, port.NewFileSessions(t.TempDir()))
}

func StartPlan(
	t *testing.T,
	plan fake.Script,
	sessions port.Sessions,
) *Rig {
	t.Helper()
	return startWith(t, plan, sessions, rpc.MCPConfig{})
}

func StartWithTools(
	t *testing.T,
	source string,
	tools rpc.MCPConfig,
) *Rig {
	t.Helper()
	plan, err := fake.Parse([]byte(source))
	require.NoError(t, err)
	return startWith(t, plan, port.NewFileSessions(t.TempDir()), tools)
}

func startWith(
	t *testing.T,
	plan fake.Script,
	sessions port.Sessions,
	tools rpc.MCPConfig,
) (
	r *Rig,
) {
	t.Helper()
	pauses := &PauseLog{}
	server, err := codex.New(plan, pauses.Pace, port.Sequence("id"), sessions, mcp.NewMCPClient(tools))
	require.NoError(t, err)
	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()
	r = &Rig{
		t:        t,
		Input:    inWriter,
		frames:   make(chan Message, frameBuffer),
		done:     make(chan error, 1),
		Pauses:   pauses,
		Sessions: sessions,
		Decision: "accept",
	}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		r.done <- errors.Join(server.Serve(ctx, inReader, outWriter), outWriter.Close())
	}()
	go r.read(outReader)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, inWriter.Close())
		<-stopped
	})
	return r
}

func (r *Rig) read(
	out io.Reader,
) {
	scanner := bufio.NewScanner(out)
	scanner.Buffer(nil, frameLimit)
	for scanner.Scan() {
		var decoded Message
		if err := json.Unmarshal(scanner.Bytes(), &decoded); err != nil {
			decoded = Message{Raw: scanner.Text()}
		}
		r.frames <- decoded
	}
	close(r.frames)
}

func (r *Rig) Write(
	line string,
) {
	r.t.Helper()
	_, err := io.WriteString(r.Input, line+"\n")
	require.NoError(r.t, err)
}

func (r *Rig) Send(
	method string,
	params any,
) json.RawMessage {
	r.t.Helper()
	r.lastID++
	id := json.RawMessage(`"` + method + "-" + idAlphabet[r.lastID:r.lastID+1] + `"`)
	line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	require.NoError(r.t, err)
	r.Write(string(line))
	return id
}

func (r *Rig) Respond(
	id json.RawMessage,
	result any,
) {
	r.t.Helper()
	line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	require.NoError(r.t, err)
	r.Write(string(line))
}

func (r *Rig) Next() Message {
	r.t.Helper()
	if len(r.backlog) > 0 {
		head := r.backlog[0]
		r.backlog = r.backlog[1:]
		return head
	}
	select {
	case received, open := <-r.frames:
		require.True(r.t, open, "the server closed its output")
		return received
	case <-time.After(waitLimit):
		require.FailNow(r.t, "no frame from the server")
	}
	return Message{}
}

func (r *Rig) Call(
	method string,
	params any,
) Message {
	r.t.Helper()
	id := r.Send(method, params)
	var skipped []Message
	for {
		received := r.Next()
		if string(received.ID) == string(id) && received.Method == "" {
			r.backlog = append(skipped, r.backlog...)
			return received
		}
		skipped = append(skipped, received)
	}
}

func (r *Rig) Begin() {
	r.t.Helper()
	require.NotEmpty(r.t, r.Call("initialize", map[string]any{}).Result["userAgent"])
	reply := r.Call("thread/start", map[string]any{"cwd": "/work"})
	thread, isMap := reply.Result["thread"].(map[string]any)
	require.True(r.t, isMap)
	r.Thread, _ = thread["id"].(string)
	require.Equal(r.t, "thread/started", r.Next().Method)
}

func (r *Rig) Turn(
	prompt string,
) []Message {
	r.t.Helper()
	r.StartTurn(prompt)
	return r.Collect()
}

func (r *Rig) StartTurn(
	prompt string,
) string {
	r.t.Helper()
	input := []any{map[string]any{"type": "text", "text": prompt}}
	reply := r.Call("turn/start", map[string]any{"threadId": r.Thread, "input": input})
	started, isMap := reply.Result["turn"].(map[string]any)
	require.True(r.t, isMap)
	turnID, _ := started["id"].(string)
	return turnID
}

func (r *Rig) Collect() []Message {
	r.t.Helper()
	var seen []Message
	for {
		received := r.Next()
		seen = append(seen, received)
		if received.Method != "" && received.ID != nil {
			r.Respond(received.ID, r.answerFor())
		}
		if received.Method == methodTurn && received.Params["threadId"] == r.Thread {
			return seen
		}
	}
}

func (r *Rig) answerFor() any {
	if r.Answer != nil {
		return r.Answer
	}
	return map[string]any{"decision": r.Decision, "action": "accept"}
}

func (r *Rig) WaitDone() error {
	r.t.Helper()
	select {
	case err := <-r.done:
		return err
	case <-time.After(waitLimit):
		require.FailNow(r.t, "the server did not stop")
	}
	return nil
}

func (r *Rig) AwaitTrace(
	entry string,
) []Message {
	r.t.Helper()
	var seen []Message
	for {
		received := r.Next()
		seen = append(seen, received)
		if Trace([]Message{received})[0] == entry {
			return seen
		}
	}
}

func (r *Rig) UntilCompleted() Message {
	r.t.Helper()
	for {
		received := r.Next()
		if received.Method == methodTurn {
			return received
		}
	}
}

func (r *Rig) Finish() error {
	r.t.Helper()
	require.NoError(r.t, r.Input.Close())
	select {
	case err := <-r.done:
		return err
	case <-time.After(waitLimit):
		require.FailNow(r.t, "the server did not stop")
	}
	return nil
}
