package storm_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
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
	key := params["name"].(string) + "/" + string(rune('0'+id))
	if held, ok := s.stored[key]; ok && !s.repeats {
		_, _ = w.Write([]byte(held))
		return
	}
	answer := `{"result":{"content":[{"text":"run ` + string(rune('0'+len(s.stored)+len(s.seen))) + `"}]}}`
	s.stored[key] = answer
	_, _ = w.Write([]byte(answer))
}

type mcpEngine struct{}

func (mcpEngine) Resolve(
	_ engine.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: "GET", Path: "/" + action}, nil
}

func (mcpEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	switch request.Path {
	case "/home.thread.get":
		return client.Response{Status: http.StatusOK, Body: []byte(`{"data":{"liveRunnerId":"seg-1"}}`)}, nil
	}
	return client.Response{Status: http.StatusOK, Body: []byte(`{}`)}, nil
}

func mcpEnv(
	t *testing.T,
	server *mcpServer,
) storm.Env {
	t.Helper()
	listener := httptest.NewServer(server)
	t.Cleanup(listener.Close)
	endpoint, err := client.NewEndpoint(listener.URL)
	require.NoError(t, err)
	return storm.Env{Caller: mcpEngine{}, Resolver: mcpEngine{}, Endpoint: func() (client.Endpoint, error) { return endpoint, nil }}
}

func TestOpenMCPListsEveryPageAndCarriesTheSession(t *testing.T) {
	server := &mcpServer{stored: map[string]string{}}
	env := mcpEnv(t, server)
	endpoint, err := env.Endpoint()
	require.NoError(t, err)

	session, err := storm.OpenMCP(context.Background(), endpoint, storm.Runner{Segid: "seg-1", Token: "tok"}, "crw")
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

	_, err = storm.OpenMCP(context.Background(), endpoint, storm.Runner{Segid: "seg-1", Token: "wrong"}, "crw")

	require.ErrorIs(t, err, storm.ErrMCPRefuse)
}

func TestStormTools(t *testing.T) {
	tests := []struct {
		name    string
		server  *mcpServer
		wantErr error
	}{
		{name: "a repeated call id returns the stored result", server: &mcpServer{stored: map[string]string{}}},
		{name: "a tool that runs again is caught", server: &mcpServer{stored: map[string]string{}, repeats: true}, wantErr: storm.ErrDiverged},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := mcpEnv(t, tc.server)

			err := storm.StormTools(context.Background(), env, storm.World{SpaceID: "s", ThreadID: "t"}, storm.Runner{Segid: "seg-1", Token: "tok"}, "crw")

			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestFindRunner(t *testing.T) {
	home := t.TempDir()
	runner := filepath.Join(home, "projects", "p", "runners", "seg-1-claude")
	other := filepath.Join(home, "projects", "p", "runners", "seg-10-claude")
	for dir, token := range map[string]string{runner: "tok", other: "other"} {
		require.NoError(t, os.MkdirAll(dir, 0o700))
		config := `{"mcpServers":{"crw":{"headers":{"Authorization":"Bearer ` + token + `"}},"crw_git":{"headers":{"Authorization":"Bearer ` + token + `"}}}}`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "mcp.json"), []byte(config), 0o600))
	}
	env := storm.Env{Caller: mcpEngine{}, Resolver: mcpEngine{}, Home: home}

	found, err := storm.FindRunner(context.Background(), env, storm.World{SpaceID: "s", ThreadID: "t"})

	require.NoError(t, err)
	require.Equal(t, storm.Runner{Segid: "seg-1", Token: "tok", Servers: []string{"crw", "crw_git"}}, found)
}

func TestFindRunnerFailures(t *testing.T) {
	bare := t.TempDir()
	tokenless := t.TempDir()
	dir := filepath.Join(tokenless, "runners", "seg-1-claude")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "mcp.json"), []byte(`{"mcpServers":{"crw":{}}}`), 0o600))
	tests := []struct {
		name string
		home string
	}{
		{name: "no config for the runner", home: bare},
		{name: "a config without a token", home: tokenless},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := storm.Env{Caller: mcpEngine{}, Resolver: mcpEngine{}, Home: tc.home}

			_, err := storm.FindRunner(context.Background(), env, storm.World{SpaceID: "s", ThreadID: "t"})

			require.ErrorIs(t, err, storm.ErrNoRunner)
		})
	}
}

func TestArguments(t *testing.T) {
	tests := []struct {
		name   string
		schema string
		want   map[string]any
	}{
		{name: "no required property", schema: `{"type":"object","properties":{"a":{"type":"string"}}}`, want: map[string]any{}},
		{
			name:   "one sample per required type",
			schema: `{"required":["s","i","b","a","o","e"],"properties":{"s":{"type":"string"},"i":{"type":"integer","minimum":5},"b":{"type":"boolean"},"a":{"type":"array"},"o":{"type":"object"},"e":{"enum":["x","y"]}}}`,
			want:   map[string]any{"s": "storm", "i": float64(5), "b": false, "a": []any{}, "o": map[string]any{}, "e": "x"},
		},
		{name: "an integer without a minimum is one", schema: `{"required":["n"],"properties":{"n":{"type":"number"}}}`, want: map[string]any{"n": 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var schema map[string]any
			require.NoError(t, json.Unmarshal([]byte(tc.schema), &schema))
			require.Equal(t, tc.want, storm.Arguments(schema))
		})
	}
}

func TestEveryToolTheRunningEngineListsIsCalledTwiceWithOneRequestID(t *testing.T) {
	if engine.FakesDir() == "" {
		t.Skip("a live runner needs the fake provider CLIs; set CROWBAR_FLOWS_FAKES")
	}
	script, err := filepath.Abs(filepath.Join(providerScripts, "hang.yaml"))
	require.NoError(t, err)
	rig := startRig(t, storm.Config{Provider: script})
	ctx, cancel := context.WithTimeout(context.Background(), faultDeadline)
	defer cancel()
	env := envOver(t, rig)
	world := seeded(ctx, t, rig)
	require.Equal(t, http.StatusOK, call(ctx, t, rig, "home.thread.prompt", map[string]any{
		"projectId": world.SpaceID, "id": world.ThreadID, "text": "hold the runner", "clientRequestId": uuid.NewString(),
	}).Status)
	var runner storm.Runner
	require.Eventually(t, func() bool {
		var findErr error
		runner, findErr = storm.FindRunner(ctx, env, world)
		return findErr == nil
	}, time.Minute, 100*time.Millisecond, "the thread never got a live runner")

	require.Contains(t, runner.Servers, "crw")
	for _, server := range runner.Servers {
		t.Run(server, func(t *testing.T) {
			require.NoError(t, storm.StormTools(ctx, env, world, runner, server))
		})
	}
}
