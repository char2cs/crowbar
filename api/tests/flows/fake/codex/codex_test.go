package codex_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	frameBuffer = 4096
	waitLimit   = 10 * time.Second
	methodTurn  = "turn/completed"
	fixtureDir  = "../../../../internal/engine/agent/internal/protocol/testdata/fixtures/codex"
)

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  map[string]any  `json:"params"`
	Result  map[string]any  `json:"result"`
	Error   map[string]any  `json:"error"`
	Raw     string          `json:"-"`
}

type pauseLog struct {
	mu     sync.Mutex
	values []int
}

func (p *pauseLog) pace(
	ctx context.Context,
	ms int,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.values = append(p.values, ms)
	return nil
}

func (p *pauseLog) recorded() []int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]int(nil), p.values...)
}

type rig struct {
	t        *testing.T
	input    *io.PipeWriter
	frames   chan message
	done     chan error
	pauses   *pauseLog
	sessions port.Sessions
	decision string
	answer   any
	backlog  []message
	lastID   int
	thread   string
}

func start(
	t *testing.T,
	source string,
) *rig {
	t.Helper()
	plan, err := script.Parse([]byte(source))
	require.NoError(t, err)
	return startPlan(t, plan, port.NewFileSessions(t.TempDir()))
}

func startPlan(
	t *testing.T,
	plan script.Script,
	sessions port.Sessions,
) (
	r *rig,
) {
	t.Helper()
	pauses := &pauseLog{}
	server, err := codex.New(plan, pauses.pace, port.Sequence("id"), sessions)
	require.NoError(t, err)
	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()
	r = &rig{
		t:        t,
		input:    inWriter,
		frames:   make(chan message, frameBuffer),
		done:     make(chan error, 1),
		pauses:   pauses,
		sessions: sessions,
		decision: "accept",
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		r.done <- server.Serve(ctx, inReader, outWriter)
		_ = outWriter.Close()
	}()
	go r.read(outReader)
	t.Cleanup(func() {
		cancel()
		_ = inWriter.Close()
	})
	return r
}

func (r *rig) read(
	out io.Reader,
) {
	scanner := bufio.NewScanner(out)
	scanner.Buffer(nil, 1<<22)
	for scanner.Scan() {
		var decoded message
		if err := json.Unmarshal(scanner.Bytes(), &decoded); err != nil {
			decoded = message{Raw: scanner.Text()}
		}
		r.frames <- decoded
	}
	close(r.frames)
}

func (r *rig) write(
	line string,
) {
	r.t.Helper()
	_, err := io.WriteString(r.input, line+"\n")
	require.NoError(r.t, err)
}

func (r *rig) send(
	method string,
	params any,
) json.RawMessage {
	r.t.Helper()
	r.lastID++
	id := json.RawMessage(`"` + method + "-" + string(rune('a'+r.lastID)) + `"`)
	line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	require.NoError(r.t, err)
	r.write(string(line))
	return id
}

func (r *rig) respond(
	id json.RawMessage,
	result any,
) {
	r.t.Helper()
	line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	require.NoError(r.t, err)
	r.write(string(line))
}

func (r *rig) next() message {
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
	return message{}
}

func (r *rig) call(
	method string,
	params any,
) message {
	r.t.Helper()
	id := r.send(method, params)
	var skipped []message
	for {
		received := r.next()
		if string(received.ID) == string(id) && received.Method == "" {
			r.backlog = append(skipped, r.backlog...)
			return received
		}
		skipped = append(skipped, received)
	}
}

func (r *rig) begin() {
	r.t.Helper()
	require.NotEmpty(r.t, r.call("initialize", map[string]any{}).Result["userAgent"])
	reply := r.call("thread/start", map[string]any{"cwd": "/work"})
	thread, isMap := reply.Result["thread"].(map[string]any)
	require.True(r.t, isMap)
	r.thread, _ = thread["id"].(string)
	require.Equal(r.t, "thread/started", r.next().Method)
}

func (r *rig) turn(
	prompt string,
) []message {
	r.t.Helper()
	r.startTurn(prompt)
	return r.collect()
}

func (r *rig) startTurn(
	prompt string,
) string {
	r.t.Helper()
	input := []any{map[string]any{"type": "text", "text": prompt}}
	reply := r.call("turn/start", map[string]any{"threadId": r.thread, "input": input})
	started, isMap := reply.Result["turn"].(map[string]any)
	require.True(r.t, isMap)
	turnID, _ := started["id"].(string)
	return turnID
}

func (r *rig) collect() []message {
	r.t.Helper()
	var seen []message
	for {
		received := r.next()
		seen = append(seen, received)
		if received.Method != "" && received.ID != nil {
			r.respond(received.ID, r.answerFor())
		}
		if received.Method == methodTurn && received.Params["threadId"] == r.thread {
			return seen
		}
	}
}

func (r *rig) answerFor() any {
	if r.answer != nil {
		return r.answer
	}
	return map[string]any{"decision": r.decision, "action": "accept"}
}

func (r *rig) waitDone() error {
	r.t.Helper()
	select {
	case err := <-r.done:
		return err
	case <-time.After(waitLimit):
		require.FailNow(r.t, "the server did not stop")
	}
	return nil
}

func (r *rig) awaitTrace(
	entry string,
) []message {
	r.t.Helper()
	var seen []message
	for {
		received := r.next()
		seen = append(seen, received)
		if trace([]message{received})[0] == entry {
			return seen
		}
	}
}

func (r *rig) untilCompleted() message {
	r.t.Helper()
	for {
		received := r.next()
		if received.Method == methodTurn {
			return received
		}
	}
}

func (r *rig) finish() error {
	r.t.Helper()
	require.NoError(r.t, r.input.Close())
	select {
	case err := <-r.done:
		return err
	case <-time.After(waitLimit):
		require.FailNow(r.t, "the server did not stop")
	}
	return nil
}

func trace(
	messages []message,
) (
	traced []string,
) {
	traced = make([]string, 0, len(messages))
	for _, received := range messages {
		entry := received.Method
		if item, isItem := received.Params["item"].(map[string]any); isItem {
			entry += ":" + text(item["type"])
		}
		traced = append(traced, entry)
	}
	return traced
}

func text(
	value any,
) string {
	asText, _ := value.(string)
	return asText
}

func find(
	messages []message,
	method string,
) message {
	for _, received := range messages {
		if received.Method == method {
			return received
		}
	}
	return message{}
}

func items(
	messages []message,
	method string,
	itemType string,
) (
	found []map[string]any,
) {
	for _, received := range messages {
		item, isItem := received.Params["item"].(map[string]any)
		matches := received.Method == method && isItem
		if matches && item["type"] == itemType {
			found = append(found, item)
		}
	}
	return found
}

func completion(
	messages []message,
) map[string]any {
	for index := len(messages) - 1; index >= 0; index-- {
		if messages[index].Method == methodTurn {
			completed, _ := messages[index].Params["turn"].(map[string]any)
			return completed
		}
	}
	return nil
}

func TestNew(t *testing.T) {
	plan, err := script.Parse([]byte("steps: [{do: text, text: hi}, {do: hang}]\n"))
	require.NoError(t, err)
	server, err := codex.New(plan, port.SystemPacer, port.Sequence("id"), port.NewFileSessions(t.TempDir()))
	require.NoError(t, err)
	require.NotNil(t, server)
}

func TestServeHandshake(t *testing.T) {
	r := start(t, "steps: [{do: text, text: hi}]\n")
	r.begin()
	require.NotEmpty(t, r.thread)
	unknown := r.call("config/mcpServer/reload", map[string]any{})
	require.Empty(t, unknown.Result)
	require.Nil(t, unknown.Error)
	require.NoError(t, r.finish())
}

func requireShape(
	t *testing.T,
	name string,
	ours any,
	fixture any,
) {
	t.Helper()
	switch shape := ours.(type) {
	case map[string]any:
		recorded, isMap := fixture.(map[string]any)
		if fixture == nil {
			return
		}
		require.True(t, isMap, "%s: the fixture has no object here", name)
		for key, value := range shape {
			recordedValue, present := recorded[key]
			require.True(t, present, "%s: key %q is not in the recorded wire", name, key)
			requireShape(t, name+"."+key, value, recordedValue)
		}
	case []any:
		recorded, isList := fixture.([]any)
		empty := len(shape) == 0 || len(recorded) == 0
		if empty || !isList {
			return
		}
		requireShape(t, name+"[0]", shape[0], recorded[0])
	}
}

func fixtureParams(
	t *testing.T,
	file string,
) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtureDir, file))
	require.NoError(t, err)
	var recorded struct {
		Params map[string]any `json:"params"`
	}
	require.NoError(t, json.Unmarshal(raw, &recorded))
	return recorded.Params
}

func at(
	value any,
	path ...any,
) any {
	for _, key := range path {
		value = descend(value, key)
	}
	return value
}

func descend(
	value any,
	key any,
) any {
	switch step := key.(type) {
	case string:
		object, _ := value.(map[string]any)
		return object[step]
	case int:
		list, _ := value.([]any)
		return element(list, step)
	}
	return nil
}

func element(
	list []any,
	index int,
) any {
	if index >= len(list) {
		return nil
	}
	return list[index]
}

func mustPlan(
	t *testing.T,
	source string,
) script.Script {
	t.Helper()
	plan, err := script.Parse([]byte(source))
	require.NoError(t, err)
	return plan
}
