package testkit

import (
	"encoding/json"
	"testing"
	"time"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

type WirePeer struct {
	t         *testing.T
	WS        *websocket.Conn
	events    chan map[string]any
	requests  chan map[string]any
	responses chan map[string]any
	nextID    int
}

func (p *WirePeer) read() {
	for {
		_, data, err := p.WS.ReadMessage()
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

func (p *WirePeer) route(received map[string]any) {
	method := Text(received["method"])
	switch {
	case method == "event":
		p.events <- Object(received["params"])
	case method != "":
		p.requests <- received
	default:
		p.responses <- received
	}
}

func (p *WirePeer) Call(
	method string,
	params any,
) map[string]any {
	p.t.Helper()
	p.nextID++
	require.NoError(p.t, p.WS.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": p.nextID, "method": method, "params": params}))
	select {
	case response := <-p.responses:
		require.EqualValues(p.t, p.nextID, response["id"])
		return response
	case <-time.After(Wait):
		p.t.Fatalf("no response to %s", method)
		return nil
	}
}

func (p *WirePeer) Answer(
	request map[string]any,
	result any,
) {
	p.t.Helper()
	require.NoError(p.t, p.WS.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": request["id"], "result": result}))
}

func (p *WirePeer) NextRequest() map[string]any {
	p.t.Helper()
	select {
	case request := <-p.requests:
		return request
	case <-time.After(Wait):
		p.t.Fatal("no server request")
		return nil
	}
}

func (p *WirePeer) NextEvent() (
	event map[string]any,
	open bool,
) {
	p.t.Helper()
	select {
	case event, open = <-p.events:
		return event, open
	case <-time.After(Wait):
		p.t.Fatal("no event")
		return nil, false
	}
}

func (p *WirePeer) Until(kind string) (
	seen []map[string]any,
) {
	p.t.Helper()
	for {
		event, open := p.NextEvent()
		if !open {
			return seen
		}
		seen = append(seen, event)
		if event["type"] == kind {
			return seen
		}
	}
}

func (p *WirePeer) Create(servers ...string) string {
	p.t.Helper()
	response := p.Call("session.create", map[string]any{"source": "acp", "cwd": "/work", "editor": Editor(servers...)})
	return Text(Object(response["result"])["session_id"])
}

func (p *WirePeer) Submit(
	session string,
	prompt string,
) map[string]any {
	p.t.Helper()
	return p.Call("prompt.submit", map[string]any{"session_id": session, "text": prompt, "submission_id": "call-1"})
}

func Dial(
	t *testing.T,
	gateway *hermesfake.Gateway,
) (
	p *WirePeer,
) {
	t.Helper()
	ws, resp, err := websocket.DefaultDialer.DialContext(t.Context(), gateway.URL(), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	p = &WirePeer{
		t:         t,
		WS:        ws,
		events:    make(chan map[string]any, eventsBuffer),
		requests:  make(chan map[string]any, asksBuffer),
		responses: make(chan map[string]any, asksBuffer),
	}
	t.Cleanup(func() {
		if err := ws.Close(); err != nil {
			t.Log(err)
		}
	})
	go p.read()
	return p
}
