package ext

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/output"
	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/transport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const generousTimeout = time.Minute

type rig struct {
	deps session
	out  *bytes.Buffer
	home string
}

type seen struct {
	method string
	path   string
	body   string
}

type engine struct {
	mu      sync.Mutex
	replies map[string]string
	calls   []seen
}

func (e *engine) serve(
	w http.ResponseWriter,
	req *http.Request,
) {
	raw, _ := io.ReadAll(req.Body)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls = append(e.calls, seen{method: req.Method, path: req.URL.Path, body: string(raw)})
	_, _ = io.WriteString(w, e.replies[req.Method])
}

func (e *engine) seen() (
	calls []seen,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append(calls, e.calls...)
}

func newRig(
	t *testing.T,
	socket string,
	timeout time.Duration,
) rig {
	t.Helper()
	home := t.TempDir()
	out := &bytes.Buffer{}
	installed := local.New(filepath.Join(home, "extensions"), filepath.Join(home, extensionDatabase), slog.New(slog.NewTextHandler(io.Discard, nil)))
	return rig{
		deps: session{transport: transport.New(socket, timeout), local: installed, out: out, emit: output.Text(installed)},
		out:  out,
		home: home,
	}
}

func noEngine(
	t *testing.T,
) rig {
	t.Helper()
	return newRig(t, filepath.Join(t.TempDir(), "absent.sock"), generousTimeout)
}

func withEngine(
	t *testing.T,
	replies map[string]string,
) (
	r rig,
	held *engine,
) {
	t.Helper()
	held = &engine{replies: replies}
	return newRig(t, testutil.ServeUnix(t, http.HandlerFunc(held.serve)), generousTimeout), held
}

func reply(
	body string,
) map[string]string {
	return map[string]string{http.MethodGet: body, http.MethodPost: body, http.MethodDelete: body}
}

type usageCase struct {
	name string
	args []string
}

func TestExtUsageErrorsExitTwo(t *testing.T) {
	tests := []usageCase{
		{"install without a file", []string{"ext", "install"}},
		{"install with two files", []string{"ext", "install", "a", "b"}},
		{"uninstall without an id", []string{"ext", "uninstall"}},
		{"list with an argument", []string{"ext", "list", "x"}},
		{"an unknown flag", []string{"ext", "list", "--nope"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c usageCase) check(t *testing.T) {
	root := newRootCmd()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs(c.args)

	err := root.Execute()

	assert.Equal(t, 2, ExitCode(err))
}

func commandNames(
	cmd *cobra.Command,
) (
	names []string,
) {
	for _, sub := range cmd.Commands() {
		names = append(names, sub.Name())
		names = append(names, commandNames(sub)...)
	}
	return names
}

func TestExtOffersNoWayToTurnAnExtensionOn(t *testing.T) {
	ext, _, err := newRootCmd().Find([]string{"ext"})
	require.NoError(t, err)

	names := commandNames(ext)

	assert.ElementsMatch(t, []string{"install", "uninstall", "list"}, names)
	for _, forbidden := range []string{"enable", "approve", "grant", "on", "start"} {
		assert.NotContains(t, names, forbidden)
	}
}

func newRootCmd() (
	root *cobra.Command,
) {
	root = &cobra.Command{Use: "crowbar"}
	root.AddCommand(Command())
	return root
}
