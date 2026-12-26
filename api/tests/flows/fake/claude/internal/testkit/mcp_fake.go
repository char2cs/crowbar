package testkit

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	ReplyJSON   = "json"
	ReplyEvents = "events"
)

type MCPFake struct {
	t        *testing.T
	mutex    sync.Mutex
	Methods  []string
	Sessions []string
	Tokens   []string
	Args     []map[string]any
	tools    []string
	style    string
}

func (f *MCPFake) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	var message MCPMessage
	assert.NoError(f.t, json.NewDecoder(r.Body).Decode(&message))
	f.note(r, message)
	if message.ID == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Mcp-Session-Id", "sess-1")
	body := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,%s}`, *message.ID, f.outcome(message))
	if f.style == ReplyEvents {
		w.Header().Set("Content-Type", "text/event-stream")
		body = "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\ndata: " + body + "\n\n"
	}
	_, err := fmt.Fprint(w, body)
	assert.NoError(f.t, err)
}

func (f *MCPFake) note(
	r *http.Request,
	message MCPMessage,
) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Methods = append(f.Methods, message.Method)
	f.Sessions = append(f.Sessions, r.Header.Get("Mcp-Session-Id"))
	f.Tokens = append(f.Tokens, r.Header.Get("Authorization"))
	if arguments, ok := message.Params["arguments"].(map[string]any); ok {
		f.Args = append(f.Args, arguments)
	}
}

func (f *MCPFake) outcome(
	message MCPMessage,
) string {
	switch {
	case message.Method == "tools/list":
		return `"result":{"tools":[` + f.listing() + `]}`
	case message.Params["name"] == "explode":
		return `"error":{"code":-32000,"message":"boom"}`
	case message.Method == "tools/call":
		return `"result":{"content":[{"type":"text","text":"done"}]}`
	}
	return `"result":{}`
}

func (f *MCPFake) listing() string {
	names := make([]string, 0, len(f.tools))
	for _, name := range f.tools {
		names = append(names, fmt.Sprintf(`{"name":%q}`, name))
	}
	return strings.Join(names, ",")
}

func NewMCPFake(
	t *testing.T,
	style string,
	tools ...string,
) (
	fake *MCPFake,
	server *httptest.Server,
) {
	t.Helper()
	fake = &MCPFake{t: t, tools: tools, style: style}
	server = httptest.NewServer(fake)
	t.Cleanup(server.Close)
	return fake, server
}
