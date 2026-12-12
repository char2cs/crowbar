package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type daemonProbe struct {
	reached chan string
	tokens  chan string
}

func (p daemonProbe) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	p.reached <- r.URL.Path
	p.tokens <- body.Token
	_, _ = w.Write([]byte(`{"success":true,"data":{"rpc":{"jsonrpc":"2.0","id":1,"result":{}}}}`))
}

func TestMCP_RelaysToADaemonOnTCP(
	t *testing.T,
) {
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	probe := daemonProbe{reached: make(chan string, 1), tokens: make(chan string, 1)}
	srv := &http.Server{Handler: probe}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	tokenFile := filepath.Join(t.TempDir(), "mcp.token")
	require.NoError(t, os.WriteFile(tokenFile, []byte("TOK\n"), 0o600))
	root := newRootCmd()
	var out bytes.Buffer
	root.SetIn(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n"))
	root.SetOut(&out)
	root.SetArgs([]string{"mcp", "--host", "tcp://" + ln.Addr().String(), "--token-file", tokenFile, "--relay", "RELAY", "--server", "crw_git"})

	require.NoError(t, root.Execute())

	select {
	case path := <-probe.reached:
		require.Equal(t, "/v1/relays/RELAY/mcp/crw_git", path)
		require.Equal(t, "TOK", <-probe.tokens, "the relay authenticates with the token the spawn wrote")
	default:
		t.Fatalf("the relay never reached the daemon on %s: %s", ln.Addr(), out.String())
	}
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"result":{}}`, strings.TrimSpace(out.String()))
}
