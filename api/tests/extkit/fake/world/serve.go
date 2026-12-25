package world

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/internal/daemon"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
)

func Main(
	m *testing.M,
) {
	if os.Getenv(engineEnv) != "" {
		flag.Parse()
		os.Exit(runEngine(flag.Args()))
	}
	crowbar.Main(m)
}

func runEngine(
	args []string,
) int {
	switch {
	case len(args) > 0 && args[0] == "serve":
		return serveFake()
	case len(args) > 0 && args[0] == "ext":
		return runFakeCLI(args[1:])
	}
	return 0
}

func serveFake() (
	code int,
) {
	resolved, err := home.Resolve()
	if err != nil {
		slog.Error("fake engine", "error", err)
		return 1
	}
	homeDir := resolved.Root()
	served := daemon.New(homeDir, os.Getenv(bugEnv))
	served.Boot()
	root, err := os.OpenRoot(homeDir)
	if err != nil {
		slog.Error("fake engine", "error", err)
		return 1
	}
	defer func() {
		if root.Close() != nil {
			code = 1
		}
	}()
	socket := filepath.Join(homeDir, socketName)
	if root.RemoveAll(socketName) != nil {
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil || root.WriteFile(addressFile, []byte(socket), addressMode) != nil {
		return 1
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	server := &http.Server{Handler: served.Routes(), ReadHeaderTimeout: crowbar.TestWindow}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	if _, err := fmt.Fprintln(os.Stdout, "crowbar: ready address=unix://"+socket); err != nil {
		return 1
	}
	select {
	case <-stop:
		served.Shutdown()
		return 0
	case err := <-failed:
		slog.Error("fake engine", "error", err)
		return 1
	}
}

func EngineBinary(
	t *testing.T,
	bug string,
) string {
	t.Helper()
	crowbar.RequireDispatch(t)
	self, err := os.Executable()
	require.NoError(t, err)
	script := filepath.Join(crowbar.ShortDir(t), "crowbar")
	body := fmt.Sprintf("#!/bin/sh\n%s GOCOVERDIR=%q TMPDIR=%q %s=1 %s=%s exec %q -test.run='^TestFakeEngine$' \"$@\"\n", crowbar.PromptExit, flag.Lookup("test.gocoverdir").Value.String(), os.TempDir(), engineEnv, bugEnv, bug, self)
	require.NoError(t, os.WriteFile(script, []byte(body), scriptMode))
	return script
}

func RequireBundledOutcome(
	t *testing.T,
	err error,
	wantErr []string,
) {
	t.Helper()
	if wantErr == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, install.ErrBundledMismatch)
	for _, text := range wantErr {
		require.ErrorContains(t, err, text)
	}
}

func PackageVersion(
	t *testing.T,
	path string,
) string {
	t.Helper()
	subj, err := manifest.LoadSubject(path)
	require.NoError(t, err)
	return subj.Version
}
