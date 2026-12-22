package world

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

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

func serveFake() int {
	homeDir := os.Getenv("CROWBAR_HOME")
	served := daemon.New(homeDir, os.Getenv(bugEnv))
	served.Boot()
	socket := filepath.Join(homeDir, "crowbar.sock")
	if os.RemoveAll(socket) != nil {
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil || os.WriteFile(filepath.Join(homeDir, addressFile), []byte(socket), 0o600) != nil {
		return 1
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	server := &http.Server{Handler: served.Routes(), ReadHeaderTimeout: crowbar.TestWindow}
	go func() { _ = server.Serve(listener) }()
	_, _ = fmt.Fprintln(os.Stdout, "crowbar: ready address=unix://"+socket)
	<-stop
	served.Shutdown()
	return 0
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
	body := fmt.Sprintf("#!/bin/sh\n%s=1 %s=%s exec %q -test.run='^TestFakeEngine$' \"$@\"\n", engineEnv, bugEnv, bug, self)
	require.NoError(t, os.WriteFile(script, []byte(body), 0o700))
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
