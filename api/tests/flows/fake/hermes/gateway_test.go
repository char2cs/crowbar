package hermesfake_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/ambient"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/session"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

const (
	wait         = 5 * time.Second
	basicScript  = "steps:\n  - do: text\n    text: hi\n"
	eventsBuffer = 256
	asksBuffer   = 16
)

type wirePeer struct {
	t         *testing.T
	ws        *websocket.Conn
	events    chan map[string]any
	requests  chan map[string]any
	responses chan map[string]any
	nextID    int
}

type rig struct {
	t       *testing.T
	gateway *hermesfake.Gateway
	client  *wirePeer
	exits   chan int
	relays  *relayFarm
	mu      sync.Mutex
	delays  []time.Duration
}

func newRig(
	t *testing.T,
	source string,
) *rig {
	t.Helper()
	parsed, err := script.Parse([]byte(source))
	require.NoError(t, err)
	return newRigFor(t, parsed)
}

func newRigFor(
	t *testing.T,
	parsed script.Script,
) (
	r *rig,
) {
	t.Helper()
	r = &rig{t: t, exits: make(chan int, 4), relays: &relayFarm{t: t}}
	deps := ambient.Deps{
		Sleep: r.sleep,
		Exit:  func(code int) { r.exits <- code },
		Spawn: r.relays.spawn,
	}
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, deps)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r.gateway = gateway
	r.client = r.dial()
	return r
}

func (r *rig) sleep(
	ctx context.Context,
	delay time.Duration,
) error {
	r.mu.Lock()
	r.delays = append(r.delays, delay)
	r.mu.Unlock()
	return ctx.Err()
}

func (r *rig) slept() []time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]time.Duration(nil), r.delays...)
}

func (r *rig) dial() (
	p *wirePeer,
) {
	r.t.Helper()
	ws, resp, err := websocket.DefaultDialer.DialContext(r.t.Context(), r.gateway.URL(), nil)
	require.NoError(r.t, err)
	require.NoError(r.t, resp.Body.Close())
	p = &wirePeer{
		t:         r.t,
		ws:        ws,
		events:    make(chan map[string]any, eventsBuffer),
		requests:  make(chan map[string]any, asksBuffer),
		responses: make(chan map[string]any, asksBuffer),
	}
	r.t.Cleanup(func() {
		if err := ws.Close(); err != nil {
			r.t.Log(err)
		}
	})
	go p.read()
	return p
}

func (p *wirePeer) read() {
	for {
		_, data, err := p.ws.ReadMessage()
		if err != nil {
			close(p.events)
			return
		}
		var received map[string]any
		if json.Unmarshal(data, &received) != nil {
			continue
		}
		p.route(received)
	}
}

func (p *wirePeer) route(received map[string]any) {
	method := text(received["method"])
	switch {
	case method == "event":
		p.events <- object(received["params"])
	case method != "":
		p.requests <- received
	default:
		p.responses <- received
	}
}

func (p *wirePeer) call(
	method string,
	params any,
) map[string]any {
	p.t.Helper()
	p.nextID++
	require.NoError(p.t, p.ws.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": p.nextID, "method": method, "params": params}))
	select {
	case response := <-p.responses:
		require.EqualValues(p.t, p.nextID, response["id"])
		return response
	case <-time.After(wait):
		p.t.Fatalf("no response to %s", method)
		return nil
	}
}

func (p *wirePeer) answer(
	request map[string]any,
	result any,
) {
	p.t.Helper()
	require.NoError(p.t, p.ws.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": request["id"], "result": result}))
}

func (p *wirePeer) nextRequest() map[string]any {
	p.t.Helper()
	select {
	case request := <-p.requests:
		return request
	case <-time.After(wait):
		p.t.Fatal("no server request")
		return nil
	}
}

func (p *wirePeer) nextEvent() (
	event map[string]any,
	open bool,
) {
	p.t.Helper()
	select {
	case event, open = <-p.events:
		return event, open
	case <-time.After(wait):
		p.t.Fatal("no event")
		return nil, false
	}
}

func (p *wirePeer) until(kind string) (
	seen []map[string]any,
) {
	p.t.Helper()
	for {
		event, open := p.nextEvent()
		if !open {
			return seen
		}
		seen = append(seen, event)
		if event["type"] == kind {
			return seen
		}
	}
}

func kinds(events []map[string]any) (
	names []string,
) {
	for _, event := range events {
		names = append(names, text(event["type"]))
	}
	return names
}

func payloadOf(event map[string]any) map[string]any {
	return object(event["payload"])
}

func object(value any) map[string]any {
	typed, _ := value.(map[string]any)
	return typed
}

func text(value any) string {
	typed, _ := value.(string)
	return typed
}

func errorOf(response map[string]any) map[string]any {
	return object(response["error"])
}

func requireFields(
	t *testing.T,
	got map[string]any,
	want map[string]any,
) {
	t.Helper()
	for key, value := range want {
		require.Equal(t, value, got[key], key)
	}
}

func editor(servers ...string) map[string]any {
	listed := make([]map[string]any, 0, len(servers))
	for _, name := range servers {
		listed = append(listed, map[string]any{
			"name":    name,
			"command": "crowbar",
			"args":    []string{"mcp", "--relay", "relay-1", "--server", name},
			"env":     []map[string]string{{"name": "CROWBAR_HOME", "value": "/home"}},
		})
	}
	return map[string]any{"mcp_servers": listed}
}

func (p *wirePeer) create(servers ...string) string {
	p.t.Helper()
	response := p.call("session.create", map[string]any{"source": "acp", "cwd": "/work", "editor": editor(servers...)})
	return text(object(response["result"])["session_id"])
}

func (p *wirePeer) submit(
	session string,
	prompt string,
) map[string]any {
	p.t.Helper()
	return p.call("prompt.submit", map[string]any{"session_id": session, "text": prompt, "submission_id": "call-1"})
}

func TestGatewayAnswersCapabilitiesWithAnEmptyResult(t *testing.T) {
	r := newRig(t, basicScript)

	response := r.client.call("client.capabilities", map[string]any{"server_requests": true})

	require.Empty(t, response["result"])
	require.Nil(t, errorOf(response))
}

func TestGatewayListsAnAuthenticatedProviderAndItsModel(t *testing.T) {
	r := newRig(t, basicScript)

	response := r.client.call("model.options", map[string]any{})

	result := object(response["result"])
	providers, _ := result["providers"].([]any)
	provider := object(providers[0])
	require.Equal(t, true, provider["authenticated"])
	require.Equal(t, []any{"fake-model"}, provider["models"])
	require.Equal(t, "fake", result["provider"])
	require.Equal(t, "fake-model", result["model"])
}

func TestGatewayRefusesAMethodItDoesNotKnow(t *testing.T) {
	r := newRig(t, basicScript)

	response := r.client.call("nope", map[string]any{})

	require.EqualValues(t, -32601, errorOf(response)["code"])
}

func TestGatewayAnnouncesItsEndpointAsOneJSONLine(t *testing.T) {
	r := newRig(t, basicScript)
	var out bytes.Buffer

	require.NoError(t, r.gateway.Announce(&out))

	var announced struct {
		URL       string   `json:"url"`
		Protocols []string `json:"protocols"`
	}
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(out.Bytes()), &announced))
	require.Equal(t, r.gateway.URL(), announced.URL)
	require.True(t, strings.HasPrefix(announced.URL, "ws://"))
	require.Empty(t, announced.Protocols)
}

func TestGatewayRefusesAnEmptyScript(t *testing.T) {
	_, err := hermesfake.NewGateway(t.Context(), script.Script{}, ambient.Deps{})

	require.ErrorIs(t, err, script.ErrEmptyScript)
}

func TestGatewayCloseEndsOpenConnections(t *testing.T) {
	parsed, err := script.Parse([]byte(basicScript))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, ambient.Deps{})
	require.NoError(t, err)
	ws, resp, err := websocket.DefaultDialer.DialContext(t.Context(), gateway.URL(), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	require.NoError(t, gateway.Close())

	_, _, err = ws.ReadMessage()
	require.Error(t, err)
}

type relayFarm struct {
	t       *testing.T
	mu      sync.Mutex
	spawned []peer.Server
	peers   []*fakeRelay
	failing []string
}

func (f *relayFarm) spawn(
	_ context.Context,
	server peer.Server,
) (
	peer.Peer,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	relay := newFakeRelay([]string{"get_review_scope", "set_chat_title"}, f.failing)
	f.spawned = append(f.spawned, server)
	f.peers = append(f.peers, relay)
	return relay, nil
}

func (f *relayFarm) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.spawned)
}

func TestSessionStartsOneRelayPerServerFromTheBlockItWasCreatedWith(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hi\n")
	session := r.client.create("crw", "crw_git")

	for range 2 {
		_, err := r.gateway.ListTools(t.Context(), session, "crw_git")
		require.NoError(t, err)
	}

	require.Equal(t, 1, r.relays.count())
	spawned := r.relays.spawned[0]
	require.Equal(t, "crw_git", spawned.Name)
	require.Equal(t, "crowbar", spawned.Command)
	require.Equal(t, []string{"mcp", "--relay", "relay-1", "--server", "crw_git"}, spawned.Args)
	require.Equal(t, []peer.EnvVar{{Name: "CROWBAR_HOME", Value: "/home"}}, spawned.Env)
}

func TestSessionRelayRefusals(t *testing.T) {
	tests := []struct {
		name    string
		session func(r *rig) string
		server  string
		wantErr error
	}{
		{name: "unknown server", session: func(r *rig) string { return r.client.create("crw") }, server: "crw_git", wantErr: session.ErrUnknownServer},
		{name: "unknown session", session: func(*rig) string { return "missing" }, server: "crw", wantErr: hermesfake.ErrUnknownSession},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, "steps:\n  - do: text\n    text: hi\n")

			_, err := r.gateway.ListTools(t.Context(), tc.session(r), tc.server)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestSessionRelaysCloseWithTheGateway(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hi\n")
	session := r.client.create("crw")
	_, err := r.gateway.ListTools(t.Context(), session, "crw")
	require.NoError(t, err)

	require.NoError(t, r.gateway.Close())

	require.True(t, r.relays.peers[0].closedFlag.Load())
}

func runWithServers(
	t *testing.T,
	r *rig,
	servers ...string,
) []map[string]any {
	t.Helper()
	session := r.client.create(servers...)
	require.Nil(t, errorOf(r.client.submit(session, "go")))
	return r.client.until("message.complete")
}

func TestToolStepsBecomeStartAndCompleteFrames(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		wantStart    map[string]any
		wantComplete map[string]any
	}{
		{
			name:         "a plain tool",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: terminal\n    target: ls\n    title: lists\n    input: {command: ls}\n    result: a b\n",
			wantStart:    map[string]any{"tool_id": "t1", "name": "terminal", "context": "ls", "args": map[string]any{"command": "ls"}},
			wantComplete: map[string]any{"tool_id": "t1", "name": "terminal", "summary": "lists", "result_text": "a b"},
		},
		{
			name:         "an error is its result text",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: read_file\n    error: no such file\n",
			wantStart:    map[string]any{"tool_id": "t1", "name": "read_file"},
			wantComplete: map[string]any{"result_text": "no such file"},
		},
		{
			name:         "a patch rides the completion",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: write_file\n    patch: '--- a'\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"inline_diff": "--- a"},
		},
		{
			name:         "a background command names its process",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: terminal\n    spawns_shell: proc_1\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"result": `{"output": "Background process started", "session_id": "proc_1"}`},
		},
		{
			name:         "a monitor adds its watch patterns",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: terminal\n    spawns_shell: proc_2\n    shell_kind: monitor\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"result": `{"output": "Background process started", "session_id": "proc_2", "watch_patterns": []}`},
		},
		{
			name:         "a kill answers killed",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: process_manage\n    stops_shell: proc_1\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"result": `{"status": "killed", "session_id": "proc_1"}`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, events := runScript(t, tc.source, "go")

			require.Equal(t, []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"}, kinds(events))
			requireFields(t, payloadOf(events[2]), tc.wantStart)
			requireFields(t, payloadOf(events[3]), tc.wantComplete)
		})
	}
}

func TestEachToolCallOpensItsOwnModelStep(t *testing.T) {
	_, events := runScript(t, "steps:\n  - do: tool\n    name: a\n  - do: tool\n    name: b\n", "go")

	require.Equal(t, []string{
		"message.start", "agent.step", "tool.start", "tool.complete",
		"agent.step", "tool.start", "tool.complete", "message.complete",
	}, kinds(events))
	require.InDelta(t, 2, payloadOf(events[4])["iteration"], 0)
}

func TestMCPToolsRunThroughTheRelayUnderHermesNames(t *testing.T) {
	r := newRig(t, "steps:\n  - do: tool\n    id: t1\n    name: ignored\n    mcp_server: crw_git\n    mcp_tool: get_review_scope\n    input: {base: main}\n")

	events := runWithServers(t, r, "crw_git")

	name := text(payloadOf(events[2])["name"])
	require.Regexp(t, `^mcp__editor_crw_git_[0-9a-f]{8}__get_review_scope$`, name)
	require.Equal(t, name, payloadOf(events[3])["name"])
	require.Equal(t, "called get_review_scope map[base:main]", payloadOf(events[3])["result_text"])
	require.Equal(t, 1, r.relays.count())
}

func TestMCPStepCallsTheFirstServer(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		servers   []string
		failing   []string
		wantKinds []string
		wantText  string
	}{
		{
			name:      "shown",
			source:    "steps:\n  - do: mcp\n    tool: set_chat_title\n    args: {title: hi}\n",
			servers:   []string{"crw", "crw_git"},
			wantKinds: []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"},
			wantText:  "called set_chat_title map[title:hi]",
		},
		{
			name:      "hidden",
			source:    "steps:\n  - do: mcp\n    tool: set_chat_title\n    show: false\n",
			servers:   []string{"crw"},
			wantKinds: []string{"message.start", "message.complete"},
		},
		{
			name:      "a tool the server lacks",
			source:    "steps:\n  - do: mcp\n    tool: nope\n",
			servers:   []string{"crw"},
			wantKinds: []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"},
			wantText:  "error: crw has no tool nope",
		},
		{
			name:      "a call the relay refuses",
			source:    "steps:\n  - do: mcp\n    tool: set_chat_title\n",
			servers:   []string{"crw"},
			failing:   []string{methodToolsCall},
			wantKinds: []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"},
			wantText:  "error: tools/call: relay refused: hermes: relay answered an error",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.source)
			r.relays.failing = tc.failing

			events := runWithServers(t, r, tc.servers...)

			require.Equal(t, tc.wantKinds, kinds(events))
			require.Equal(t, 1, r.relays.count())
			require.Equal(t, tc.servers[0], r.relays.spawned[0].Name)
			requireResultText(t, events, tc.wantText)
		})
	}
}

func requireResultText(
	t *testing.T,
	events []map[string]any,
	want string,
) {
	t.Helper()
	if want != "" {
		require.Equal(t, want, payloadOf(events[3])["result_text"])
	}
}

func TestMCPStepWithoutServersFailsTheTurnAndFreesTheSession(t *testing.T) {
	r := newRig(t, "steps:\n  - do: mcp\n    tool: set_chat_title\n")
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, "go")))

	require.Eventually(t, func() bool {
		return errorOf(r.client.submit(session, "again")) == nil
	}, wait, wait/100)
	require.Zero(t, r.relays.count())
}

func TestTurnStreamsAReplyAndStampsEveryFrame(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hello there\n")
	session := r.client.create()
	submitted := r.client.submit(session, "go")
	result := object(submitted["result"])

	events := r.client.until("message.complete")

	require.Equal(t, []string{"message.start", "agent.step", "message.delta", "message.complete"}, kinds(events))
	for _, event := range events {
		require.Equal(t, session, event["session_id"])
		require.Equal(t, result["admission_id"], event["admission_id"])
		require.Equal(t, result["execution_generation"], event["execution_generation"])
	}
	require.Equal(t, map[string]any{"status": "complete", "text": "hello there"}, payloadOf(events[3]))
	require.Equal(t, map[string]any{"iteration": float64(1)}, payloadOf(events[1]))
}

func TestTurnsOnOneSessionGetFreshGenerations(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: again\n")
	session := r.client.create()

	first := object(r.client.submit(session, "one")["result"])
	r.client.until("message.complete")
	var second map[string]any
	require.Eventually(t, func() bool {
		response := r.client.submit(session, "two")
		if errorOf(response) != nil {
			return false
		}
		second = object(response["result"])
		return true
	}, wait, wait/100)

	require.NotEqual(t, first["execution_generation"], second["execution_generation"])
}

func runScript(
	t *testing.T,
	source string,
	prompt string,
) (
	*rig,
	[]map[string]any,
) {
	t.Helper()
	r := newRig(t, source)
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, prompt)))
	return r, r.client.until("message.complete")
}

func texts(
	events []map[string]any,
	kind string,
) (
	found []string,
) {
	for _, event := range events {
		if event["type"] == kind {
			found = append(found, text(payloadOf(event)["text"]))
		}
	}
	return found
}

func answerAsks(
	t *testing.T,
	r *rig,
	method string,
	count int,
	want map[string]any,
) {
	t.Helper()
	asked := make([]map[string]any, 0, count)
	for range count {
		asked = append(asked, r.client.nextRequest())
	}
	for _, request := range asked {
		require.Equal(t, method, request["method"])
		params := object(request["params"])
		require.NotEmpty(t, params["request_id"])
		requireFields(t, params, want)
		r.client.answer(request, map[string]any{"choice": "once"})
	}
}

func TestAsksBecomeServerRequestsTheTurnWaitsOn(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantMethod string
		wantParams map[string]any
		wantCount  int
	}{
		{
			name:       "approval",
			source:     "steps:\n  - do: ask\n    message: run it?\n    tool_name: terminal\n    tool_target: ls\n    suggestions:\n      - {choice: session}\n",
			wantMethod: "approval",
			wantParams: map[string]any{
				"description": "run it?",
				"tool_name":   "terminal",
				"command":     "ls",
				"choices":     []any{map[string]any{"choice": "session"}},
			},
			wantCount: 1,
		},
		{
			name:       "clarify",
			source:     "steps:\n  - do: ask\n    questions:\n      - {id: q1, question: 'which?', choices: [a, b]}\n",
			wantMethod: "clarify",
			wantParams: map[string]any{"questions": []any{map[string]any{"id": "q1", "question": "which?", "choices": []any{"a", "b"}}}},
			wantCount:  1,
		},
		{
			name:       "parallel approvals",
			source:     "steps:\n  - do: ask\n    message: both\n    parallel: 2\n",
			wantMethod: "approval",
			wantParams: map[string]any{"description": "both"},
			wantCount:  2,
		},
		{
			name:       "secret by default",
			source:     "steps:\n  - do: elicit\n    message: token?\n",
			wantMethod: "secret",
			wantParams: map[string]any{"prompt": "token?"},
			wantCount:  1,
		},
		{
			name:       "elicitation named by its mode",
			source:     "steps:\n  - do: elicit\n    message: password?\n    mode: sudo\n",
			wantMethod: "sudo",
			wantParams: map[string]any{"prompt": "password?"},
			wantCount:  1,
		},
		{
			name:       "approval before a tool",
			source:     "steps:\n  - do: tool\n    name: terminal\n    target: rm x\n    ask:\n      message: delete?\n",
			wantMethod: "approval",
			wantParams: map[string]any{"description": "delete?", "tool_name": "terminal", "command": "rm x"},
			wantCount:  1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.source)
			session := r.client.create()
			require.Nil(t, errorOf(r.client.submit(session, "go")))

			answerAsks(t, r, tc.wantMethod, tc.wantCount, tc.wantParams)

			events := r.client.until("message.complete")
			require.Equal(t, "complete", payloadOf(events[len(events)-1])["status"])
		})
	}
}

func TestAnAskHoldsTheTurnUntilItIsAnswered(t *testing.T) {
	r := newRig(t, "steps:\n  - do: ask\n    message: ok?\n  - do: text\n    text: after\n")
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, "go")))
	request := r.client.nextRequest()
	before := r.client.until("message.start")
	require.Equal(t, []string{"message.start"}, kinds(before))

	r.client.answer(request, map[string]any{"choice": "deny"})

	require.Equal(t, []string{"agent.step", "message.delta", "message.complete"}, kinds(r.client.until("message.complete")))
}

func TestSubagentFramesWrapItsNestedSteps(t *testing.T) {
	source := "steps:\n  - do: subagent\n    id: s1\n    title: research\n    result: found it\n    tool_uses: 3\n    steps:\n      - do: tool\n        name: web_search\n"

	_, events := runScript(t, source, "go")

	require.Equal(t, []string{
		"message.start", "subagent.start", "agent.step", "tool.start", "tool.complete", "subagent.complete", "message.complete",
	}, kinds(events))
	require.Equal(t, map[string]any{"subagent_id": "s1", "goal": "research"}, payloadOf(events[1]))
	require.Equal(t, map[string]any{
		"subagent_id": "s1", "goal": "research", "status": "completed", "summary": "found it", "tool_count": float64(3),
	}, payloadOf(events[5]))
}

func TestRepeatRunsItsStepsEveryTime(t *testing.T) {
	r, events := runScript(t, "steps:\n  - do: repeat\n    times: 2\n    steps:\n      - do: sleep\n        ms: 1\n", "go")

	require.Equal(t, []string{"message.start", "message.complete"}, kinds(events))
	require.Equal(t, []time.Duration{time.Millisecond, time.Millisecond}, r.slept())
}

func TestTelemetryBecomesSessionUsage(t *testing.T) {
	source := "steps:\n  - do: telemetry\n    input_tokens: 10\n    output_tokens: 20\n    context: {used_tokens: 30, capacity_tokens: 100, used_percent: 30}\n    cost: {total_usd: 0.5}\n    model: {id: fake-model}\n"

	_, events := runScript(t, source, "go")

	require.Equal(t, map[string]any{"usage": map[string]any{
		"input": float64(10), "output": float64(20),
		"context_used": float64(30), "context_max": float64(100), "context_percent": float64(30),
		"cost_usd": 0.5, "model": "fake-model",
	}}, payloadOf(events[1]))
}

func TestStepsThatEndTheTurnEarly(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantStatus string
		wantFields map[string]any
	}{
		{
			name:       "stop completes with its own status and text",
			source:     "steps:\n  - do: stop\n    status: interrupted\n    message: bye\n  - do: text\n    text: never\n",
			wantStatus: "interrupted",
			wantFields: map[string]any{"text": "bye"},
		},
		{
			name:       "stop defaults to a complete turn",
			source:     "steps:\n  - do: stop\n",
			wantStatus: "complete",
			wantFields: map[string]any{"text": ""},
		},
		{
			name:       "fail reports the error surface",
			source:     "steps:\n  - do: fail\n    reason: boom\n    detail: why\n    kind: rate_limit\n    message: text\n  - do: text\n    text: never\n",
			wantStatus: "error",
			wantFields: map[string]any{"error": "boom", "failure_reason": "why", "text": "text", "error_surface": map[string]any{"code": "rate_limit"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, events := runScript(t, tc.source, "go")

			require.Equal(t, []string{"message.start", "message.complete"}, kinds(events))
			require.Equal(t, tc.wantStatus, payloadOf(events[1])["status"])
			requireFields(t, payloadOf(events[1]), tc.wantFields)
		})
	}
}

func awaitExit(
	t *testing.T,
	r *rig,
) int {
	t.Helper()
	select {
	case code := <-r.exits:
		return code
	case <-time.After(wait):
		t.Fatal("the gateway never asked to exit")
		return 0
	}
}

func TestExitStepsCloseTheConnectionAndLeaveWithTheirCode(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantCode   int
		wantDelays []time.Duration
	}{
		{name: "exit code", source: "steps:\n  - do: exit\n    code: 3\n", wantCode: 3},
		{name: "default exit code", source: "steps:\n  - do: exit\n", wantCode: 1},
		{name: "slow exit", source: "steps:\n  - do: slow-exit\n    ms: 40\n", wantDelays: []time.Duration{40 * time.Millisecond}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.source)
			session := r.client.create()
			require.Nil(t, errorOf(r.client.submit(session, "go")))

			events := r.client.until("message.complete")

			require.Equal(t, []string{"message.start"}, kinds(events))
			require.Equal(t, tc.wantCode, awaitExit(t, r))
			require.Equal(t, tc.wantDelays, r.slept())
		})
	}
}

func TestLoseSessionDropsTheConnectionAndEverySession(t *testing.T) {
	r := newRig(t, "steps:\n  - do: lose-session\n")
	session := r.client.create("crw")
	require.Nil(t, errorOf(r.client.submit(session, "go")))
	r.client.until("message.complete")

	reconnected := r.dial()
	response := reconnected.call("session.resume", map[string]any{"session_id": session, "omit_messages": true, "editor": editor("crw")})

	requireSessionLost(t, response)
}

func TestSpeechStepsBecomeWireEvents(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		prompt     string
		wantKinds  []string
		wantDeltas []string
		wantReason []string
		wantInter  []string
		wantFinal  string
		wantDelays []time.Duration
	}{
		{
			name:       "chunked text pauses between chunks",
			source:     "steps:\n  - do: text\n    text: abcdef\n    chunk: 2\n    every_ms: 10\n",
			wantKinds:  []string{"message.start", "agent.step", "message.delta", "message.delta", "message.delta", "message.complete"},
			wantDeltas: []string{"ab", "cd", "ef"},
			wantFinal:  "abcdef",
			wantDelays: []time.Duration{10 * time.Millisecond, 10 * time.Millisecond},
		},
		{
			name:       "echo repeats the prompt behind its prefix",
			source:     "steps:\n  - do: echo\n    prefix: 'you said: '\n",
			prompt:     "hi",
			wantKinds:  []string{"message.start", "agent.step", "message.delta", "message.complete"},
			wantDeltas: []string{"you said: hi"},
			wantFinal:  "you said: hi",
		},
		{
			name:       "reasoning shares the model call of the text that follows",
			source:     "steps:\n  - do: reason\n    text: thinking\n  - do: text\n    text: done\n",
			wantKinds:  []string{"message.start", "agent.step", "reasoning.delta", "message.delta", "message.complete"},
			wantDeltas: []string{"done"},
			wantReason: []string{"thinking"},
			wantFinal:  "done",
		},
		{
			name:      "text without streaming arrives whole as interim",
			source:    "steps:\n  - do: text\n    text: whole\n    stream: false\n",
			wantKinds: []string{"message.start", "agent.step", "message.interim", "message.complete"},
			wantInter: []string{"whole"},
			wantFinal: "whole",
		},
		{
			name:       "text without completion leaves no reply",
			source:     "steps:\n  - do: text\n    text: live\n    complete: false\n",
			wantKinds:  []string{"message.start", "agent.step", "message.delta", "message.complete"},
			wantDeltas: []string{"live"},
		},
		{
			name:       "sleep pauses the turn",
			source:     "steps:\n  - do: sleep\n    ms: 250\n",
			wantKinds:  []string{"message.start", "message.complete"},
			wantDelays: []time.Duration{250 * time.Millisecond},
		},
		{
			name:      "garbage and post become frames of the named type",
			source:    "steps:\n  - do: garbage\n    event: message.bogus\n    raw: '}{'\n  - do: post\n    event: notice\n    body: {message: heads up}\n",
			wantKinds: []string{"message.start", "message.bogus", "notice", "message.complete"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, events := runScript(t, tc.source, tc.prompt)

			require.Equal(t, tc.wantKinds, kinds(events))
			require.Equal(t, tc.wantDeltas, texts(events, "message.delta"))
			require.Equal(t, tc.wantReason, texts(events, "reasoning.delta"))
			require.Equal(t, tc.wantInter, texts(events, "message.interim"))
			require.Equal(t, tc.wantFinal, payloadOf(events[len(events)-1])["text"])
			require.Equal(t, tc.wantDelays, r.slept())
		})
	}
}

func TestAStepWithTheWrongActionFailsTheTurnAndFreesTheSession(t *testing.T) {
	mismatched := script.Script{Steps: []sequence.Step{{Kind: stepkind.KindText, Action: &disrupt.Sleep{}}}}
	r := newRigFor(t, mismatched)
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, "go")))

	require.Eventually(t, func() bool {
		return errorOf(r.client.submit(session, "again")) == nil
	}, wait, wait/100)
}

func TestStepsTheWireCannotCarryAreSkipped(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "plan", source: "  - do: plan\n    steps:\n      - {text: a, status: pending}\n"},
		{name: "plan step", source: "  - do: plan-step\n    id: a\n"},
		{name: "diff", source: "  - do: diff\n    text: '--- a'\n"},
		{name: "compact", source: "  - do: compact\n"},
		{name: "screen", source: "  - do: screen\n    text: shown\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, events := runScript(t, "steps:\n"+tc.source+"  - do: text\n    text: after\n", "go")

			require.Equal(t, []string{"message.start", "agent.step", "message.delta", "message.complete"}, kinds(events))
		})
	}
}

const shellRelay = `while IFS= read -r line; do
  id=$(printf '%s' "$line" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
  case "$line" in
    *'"initialize"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{}}\n' "$id" ;;
    *'"tools/list"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"%s"}]}}\n' "$id" "$RELAY_TOOL" ;;
  esac
done`

func TestExecSpawnSpeaksMCPWithAChildProcess(t *testing.T) {
	parsed, err := script.Parse([]byte("steps:\n  - do: text\n    text: hi\n"))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, ambient.Deps{Spawn: peer.ExecSpawn})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r := &rig{t: t, gateway: gateway}
	client := r.dial()
	response := client.call("session.create", map[string]any{"editor": map[string]any{"mcp_servers": []map[string]any{{
		"name":    "crw",
		"command": "sh",
		"args":    []string{"-c", shellRelay},
		"env":     []map[string]string{{"name": "RELAY_TOOL", "value": "from-env"}},
	}}}})
	session := text(object(response["result"])["session_id"])

	names, err := gateway.ListTools(t.Context(), session, "crw")

	require.NoError(t, err)
	require.Equal(t, []string{"from-env"}, names)
}

func TestExecSpawnReportsACommandThatCannotStart(t *testing.T) {
	parsed, err := script.Parse([]byte("steps:\n  - do: text\n    text: hi\n"))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, ambient.Deps{Spawn: peer.ExecSpawn})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r := &rig{t: t, gateway: gateway}
	client := r.dial()
	response := client.call("session.create", map[string]any{"editor": map[string]any{"mcp_servers": []map[string]any{{
		"name":    "crw",
		"command": "/nonexistent/crowbar",
	}}}})
	session := text(object(response["result"])["session_id"])

	_, err = gateway.ListTools(t.Context(), session, "crw")

	require.ErrorContains(t, err, "spawn relay crw")
}

func TestExecSpawnReportsARelayThatClosesItsOutput(t *testing.T) {
	parsed, err := script.Parse([]byte("steps:\n  - do: text\n    text: hi\n"))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, ambient.Deps{Spawn: peer.ExecSpawn})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r := &rig{t: t, gateway: gateway}
	client := r.dial()
	response := client.call("session.create", map[string]any{"editor": map[string]any{"mcp_servers": []map[string]any{{
		"name":    "crw",
		"command": "sh",
		"args":    []string{"-c", "read line"},
	}}}})
	session := text(object(response["result"])["session_id"])

	_, err = gateway.ListTools(t.Context(), session, "crw")

	require.ErrorIs(t, err, peer.ErrPeerClosed)
}

const (
	methodInitialize = "initialize"
	methodToolsList  = "tools/list"
	methodToolsCall  = "tools/call"
	relayBuffer      = 16
)

type fakeRelay struct {
	tools      []string
	failing    []string
	out        chan []byte
	closedFlag atomic.Bool
}

func newFakeRelay(
	tools []string,
	failing []string,
) *fakeRelay {
	return &fakeRelay{tools: tools, failing: failing, out: make(chan []byte, relayBuffer)}
}

func (f *fakeRelay) Send(line []byte) error {
	var request struct {
		ID     *int            `json:"id"`
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(line, &request); err != nil {
		return err
	}
	if request.ID == nil {
		return nil
	}
	f.out <- []byte(`{"jsonrpc":"2.0","method":"notifications/progress"}`)
	f.out <- f.answer(*request.ID, request.Method, request.Params)
	return nil
}

func (f *fakeRelay) answer(
	id int,
	method string,
	params json.RawMessage,
) []byte {
	if slices.Contains(f.failing, method) {
		return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":-32000,"message":"relay refused"}}`, id))
	}
	switch method {
	case methodToolsList:
		listed := make([]map[string]string, 0, len(f.tools))
		for _, name := range f.tools {
			listed = append(listed, map[string]string{"name": name})
		}
		return marshalResponse(id, map[string]any{"tools": listed})
	case methodToolsCall:
		return marshalResponse(id, map[string]any{"content": []map[string]string{{"type": "text", "text": describeCall(params)}}})
	default:
		return marshalResponse(id, map[string]any{})
	}
}

func describeCall(params json.RawMessage) string {
	var call struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return err.Error()
	}
	return fmt.Sprintf("called %s %v", call.Name, call.Arguments)
}

func marshalResponse(
	id int,
	result any,
) []byte {
	encoded, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	if err != nil {
		return nil
	}
	return encoded
}

func (f *fakeRelay) Receive(ctx context.Context) (
	line []byte,
	err error,
) {
	select {
	case line = <-f.out:
		return line, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (f *fakeRelay) Close() error {
	f.closedFlag.Store(true)
	return nil
}

func TestRelayListsToolsAndSkipsFramesThatAreNotItsAnswer(t *testing.T) {
	r := newRig(t, basicScript)
	session := r.client.create("crw_git")

	names, err := r.gateway.ListTools(t.Context(), session, "crw_git")

	require.NoError(t, err)
	require.Equal(t, []string{"get_review_scope", "set_chat_title"}, names)
}

func TestRelayFailuresSurfaceAsErrMCPFailure(t *testing.T) {
	tests := []struct {
		name    string
		failing []string
	}{
		{name: "initialize refused", failing: []string{methodInitialize}},
		{name: "tools list refused", failing: []string{methodToolsList}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, basicScript)
			r.relays.failing = tc.failing
			session := r.client.create("crw_git")

			_, err := r.gateway.ListTools(t.Context(), session, "crw_git")

			require.ErrorIs(t, err, mcp.ErrMCPFailure)
		})
	}
}

func TestAConnectionThatDropsMidAskEndsTheTurnAndFreesTheSession(t *testing.T) {
	r := newRig(t, "steps:\n  - do: ask\n    message: ok?\n")
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, "go")))
	r.client.nextRequest()
	require.NoError(t, r.client.ws.Close())

	next := r.dial()
	require.Eventually(t, func() bool {
		return errorOf(next.submit(session, "again")) == nil
	}, wait, wait/100)
}

func TestAnAnswerNobodyAwaitsIsIgnored(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hi\n")

	r.client.answer(map[string]any{"id": "srv-99"}, map[string]any{})

	require.Equal(t, map[string]any{}, r.client.call("client.capabilities", map[string]any{})["result"])
}
