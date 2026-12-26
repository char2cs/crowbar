package relay

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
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

func TestMCP_RequiresRelayAndServer(
	t *testing.T,
) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no relay", []string{"mcp", "--server", "crw_git"}, "--relay"},
		{"no server", []string{"mcp", "--relay", "RELAY"}, "--server"},
		{"removed segment flag", []string{"mcp", "--relay", "R", "--server", "s", "--segment", "x"}, "segment"},
		{"removed scope flag", []string{"mcp", "--relay", "R", "--server", "s", "--project", "x"}, "project"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRootCmd()
			root.SetIn(strings.NewReader(""))
			root.SetOut(&bytes.Buffer{})
			root.SetErr(&bytes.Buffer{})
			root.SetArgs(tt.args)

			err := root.Execute()

			require.Error(t, err)
			require.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestReadRunnerToken_RereadsTheFileEachCall(
	t *testing.T,
) {
	path := filepath.Join(t.TempDir(), "mcp.token")
	require.NoError(t, os.WriteFile(path, []byte("ONE\n"), 0o600))
	first, err := readRunnerToken(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte("TWO\n"), 0o600))

	second, err := readRunnerToken(path)

	require.NoError(t, err)
	require.Equal(t, "ONE", first)
	require.Equal(t, "TWO", second)
}

func newRootCmd() (
	root *cobra.Command,
) {
	root = &cobra.Command{Use: "crowbar"}
	root.AddCommand(Command())
	return root
}
