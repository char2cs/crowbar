package hermesfake_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	wait         = 5 * time.Second
	basicScript  = "steps:\n  - do: text\n    text: hi\n"
	eventsBuffer = 256
	asksBuffer   = 16
)

type peer struct {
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
	client  *peer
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
	deps := hermesfake.Deps{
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
	p *peer,
) {
	r.t.Helper()
	ws, resp, err := websocket.DefaultDialer.DialContext(r.t.Context(), r.gateway.URL(), nil)
	require.NoError(r.t, err)
	require.NoError(r.t, resp.Body.Close())
	p = &peer{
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

func (p *peer) read() {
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

func (p *peer) route(received map[string]any) {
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

func (p *peer) call(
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

func (p *peer) answer(
	request map[string]any,
	result any,
) {
	p.t.Helper()
	require.NoError(p.t, p.ws.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": request["id"], "result": result}))
}

func (p *peer) nextRequest() map[string]any {
	p.t.Helper()
	select {
	case request := <-p.requests:
		return request
	case <-time.After(wait):
		p.t.Fatal("no server request")
		return nil
	}
}

func (p *peer) nextEvent() (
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

func (p *peer) until(kind string) (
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

func (p *peer) create(servers ...string) string {
	p.t.Helper()
	response := p.call("session.create", map[string]any{"source": "acp", "cwd": "/work", "editor": editor(servers...)})
	return text(object(response["result"])["session_id"])
}

func (p *peer) submit(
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
	_, err := hermesfake.NewGateway(t.Context(), script.Script{}, hermesfake.Deps{})

	require.ErrorIs(t, err, script.ErrEmptyScript)
}

func TestGatewayCloseEndsOpenConnections(t *testing.T) {
	parsed, err := script.Parse([]byte(basicScript))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, hermesfake.Deps{})
	require.NoError(t, err)
	ws, resp, err := websocket.DefaultDialer.DialContext(t.Context(), gateway.URL(), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	require.NoError(t, gateway.Close())

	_, _, err = ws.ReadMessage()
	require.Error(t, err)
}
