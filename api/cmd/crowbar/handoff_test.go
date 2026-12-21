package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"
	"github.com/char2cs/crowbar/api/internal/core/gateway/transport"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func newHandoffTestSocket(
	t *testing.T,
	handler http.HandlerFunc,
) (
	sock string,
) {
	t.Helper()
	return testutil.ServeUnix(t, handler)
}

func TestRunHandoffDump_PrintsHandoff(
	t *testing.T,
) {
	sock := newHandoffTestSocket(t, func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/spaces/p1/threads/chat-1/handoff", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data":    map[string]any{"handoff": "X"},
		})
	})

	var out bytes.Buffer
	err := runHandoffDump("chat-1", "p1", "unix://"+sock, &out)
	require.NoError(t, err)
	require.Equal(t, "X", out.String())
}

func TestRunHandoffDump_DaemonError(
	t *testing.T,
) {
	sock := newHandoffTestSocket(t, func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "agent chat not found",
		})
	})

	var out bytes.Buffer
	err := runHandoffDump("missing", "p1", "unix://"+sock, &out)
	require.Error(t, err)
	require.Contains(t, err.Error(), "agent chat not found")
	require.Empty(t, out.String())
}

func argvThroughShell(
	t *testing.T,
	command string,
) (
	argv []string,
) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "argv")
	cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", command)
	cmd.Env = append(os.Environ(), "CROWBAR_ARGV_OUT="+out)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	require.NoErrorf(t, cmd.Run(), "sh -c %q: %s", command, stderr.String())

	raw, err := os.ReadFile(out)
	require.NoError(t, err)
	argv = strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
	require.NotEmpty(t, argv)
	return argv
}

func argvDumper(
	t *testing.T,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "crowbar")
	script := "#!/bin/sh\n: > \"$CROWBAR_ARGV_OUT\"\n" +
		"for a in \"$@\"; do printf '%s\\0' \"$a\" >> \"$CROWBAR_ARGV_OUT\"; done\n"
	require.NoError(t, os.WriteFile(path, []byte(script), 0o755))
	return path
}

func TestHandoffDump_ParsesTheScopeFlagsRenderedMidLine(
	t *testing.T,
) {
	command := argvDumper(t) + " handoff dump --project=PROJ --home='/a b' chat-1"
	target, rest, err := newRootCmd().Find(argvThroughShell(t, command))
	require.NoError(t, err)

	require.NoError(t, target.ParseFlags(rest))

	require.Equal(t, []string{"chat-1"}, target.Flags().Args())
	space, err := target.Flags().GetString("project")
	require.NoError(t, err)
	require.Equal(t, "/v1/spaces/PROJ/threads/chat-1/handoff", client.SpaceThreadPath(space, "/chat-1/handoff"))
}

func TestHandoffDump_DialsTheSocketTheDaemonBoundForANonCleanHome(
	t *testing.T,
) {
	base, err := os.MkdirTemp("", "cb")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	t.Setenv(home.EnvVar, base+"/x/")
	ln, err := transport.NewSocket("unix://")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	reached := make(chan string, 1)
	srv := &http.Server{Handler: http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		reached <- r.URL.Path
		if _, err := w.Write([]byte(`{"success":true,"data":{"handoff":""}}`)); err != nil {
			t.Error(err)
		}
	})}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	h, err := home.Resolve()
	require.NoError(t, err)
	command := argvDumper(t) + " handoff dump --project=PROJ --home=" + h.Root() + " --host=unix://" + ln.Addr().String() + " chat-1"
	root := newRootCmd()
	root.SetArgs(argvThroughShell(t, command))

	require.NoError(t, root.Execute())

	select {
	case path := <-reached:
		require.Equal(t, "/v1/spaces/PROJ/threads/chat-1/handoff", path)
	default:
		t.Fatalf("the callback never reached the socket the daemon bound (%s)", ln.Addr())
	}
}
