package mcp_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

type mcpServer struct {
	mu       sync.Mutex
	stored   map[string]string
	repeats  bool
	seen     []string
	sessions []string
}

func (s *mcpServer) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer tok" {
		http.Error(w, "no", http.StatusUnauthorized)
		return
	}
	raw, _ := io.ReadAll(r.Body)
	var message struct {
		ID     *int           `json:"id"`
		Method string         `json:"method"`
		Params map[string]any `json:"params"`
	}
	_ = json.Unmarshal(raw, &message)
	s.seen = append(s.seen, message.Method)
	s.sessions = append(s.sessions, r.Header.Get("Mcp-Session-Id"))
	if message.ID == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Mcp-Session-Id", "session-1")
	w.Header().Set("Content-Type", "application/json")
	switch message.Method {
	case "tools/list":
		s.list(w, message.Params)
	case "tools/call":
		s.call(w, *message.ID, message.Params)
	default:
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
	}
}

func (s *mcpServer) list(
	w http.ResponseWriter,
	params map[string]any,
) {
	if params["cursor"] == "page-2" {
		_, _ = w.Write([]byte(`{"result":{"tools":[{"name":"second","inputSchema":{"type":"object"}}]}}`))
		return
	}
	_, _ = w.Write([]byte(`{"result":{"nextCursor":"page-2","tools":[{"name":"first","inputSchema":{"type":"object","required":["n"],"properties":{"n":{"type":"integer","minimum":3}}}}]}}`))
}

func (s *mcpServer) call(
	w http.ResponseWriter,
	id int,
	params map[string]any,
) {
	name, _ := params["name"].(string)
	key := name + "/" + string(rune('0'+id))
	if held, ok := s.stored[key]; ok && !s.repeats {
		_, _ = w.Write([]byte(held))
		return
	}
	answer := `{"result":{"content":[{"text":"run ` + string(rune('0'+len(s.stored)+len(s.seen))) + `"}]}}`
	s.stored[key] = answer
	_, _ = w.Write([]byte(answer))
}

func endpointOf(
	endpoint client.Endpoint,
) func() (client.Endpoint, error) {
	return func() (
		client.Endpoint,
		error,
	) {
		return endpoint, nil
	}
}

func mcpEnv(
	t *testing.T,
	server *mcpServer,
) link.Env {
	t.Helper()
	listener := httptest.NewServer(server)
	t.Cleanup(listener.Close)
	endpoint, err := client.NewEndpoint(listener.URL)
	require.NoError(t, err)
	return link.Env{Caller: double.McpEngine{Runner: "seg-1"}, Resolver: double.McpEngine{Runner: "seg-1"}, Endpoint: endpointOf(endpoint)}
}

func TestOpenMCPListsEveryPageAndCarriesTheSession(t *testing.T) {
	server := &mcpServer{stored: map[string]string{}}
	env := mcpEnv(t, server)
	endpoint, err := env.Endpoint()
	require.NoError(t, err)

	session, err := mcp.Open(context.Background(), endpoint, scene.Runner{Segid: "seg-1", Token: "tok"}, "crw")
	require.NoError(t, err)
	tools, err := session.Tools(context.Background())

	require.NoError(t, err)
	require.Equal(t, []string{"first", "second"}, []string{tools[0].Name, tools[1].Name})
	require.Equal(t, []string{"initialize", "notifications/initialized", "tools/list", "tools/list"}, server.seen)
	require.Equal(t, []string{"", "session-1", "session-1", "session-1"}, server.sessions)
}

func TestOpenMCPRefusedToken(t *testing.T) {
	env := mcpEnv(t, &mcpServer{stored: map[string]string{}})
	endpoint, err := env.Endpoint()
	require.NoError(t, err)

	_, err = mcp.Open(context.Background(), endpoint, scene.Runner{Segid: "seg-1", Token: "wrong"}, "crw")

	require.ErrorIs(t, err, mcp.ErrMCPRefuse)
}
