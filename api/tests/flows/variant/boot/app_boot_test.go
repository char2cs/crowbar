package boot_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

func pathsSpec(
	t *testing.T,
	report string,
) engine.Spec {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\nprintf '%s' '"+report+"'\n"), 0o700))
	return engine.Spec{
		Binary:   daemon.Binary{Path: binary},
		Home:     sandbox.Home{Root: t.TempDir()},
		Env:      map[string]string{sandbox.EnvPath: "/host", "KEPT": "yes"},
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
	}
}

type stubApp struct {
	err   error
	env   map[string]string
	stops int
}

func (a *stubApp) launch(
	_ context.Context,
	env map[string]string,
	_ sandbox.Home,
) (
	desk.Shell,
	func(context.Context) error,
	error,
) {
	a.env = env
	return desk.Shell{Log: "shell.log"}, a.stop, a.err
}

func (a *stubApp) stop(
	context.Context,
) error {
	a.stops++
	return nil
}

func requireAttached(
	t *testing.T,
	appBoot *boot.AppBoot,
	started domainboot.Engine,
	address string,
) {
	t.Helper()
	if address == "" {
		require.Nil(t, started)
		return
	}
	require.Equal(t, "shell.log", appBoot.Shell().Log)
	located, ok := started.(interface{ Address() string })
	require.True(t, ok)
	require.Equal(t, address, located.Address())
}

func TestAppBootStart(t *testing.T) {
	errLaunch := errors.New("no window")
	tests := []struct {
		name     string
		report   string
		launch   error
		wantErr  error
		wantAddr string
		stops    int
	}{
		{name: "the app's socket is the engine's address", report: `{"socket":"/s/crowbar.sock"}`, wantAddr: "unix:///s/crowbar.sock"},
		{name: "the app does not launch", launch: errLaunch, wantErr: errLaunch},
		{name: "paths reports no socket", report: `{}`, wantErr: engine.ErrNoSocket, stops: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := &stubApp{err: tc.launch}
			appBoot := boot.NewAppBoot(app.launch)
			started, err := appBoot.Start(context.Background(), pathsSpec(t, tc.report))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, map[string]string{"KEPT": "yes"}, app.env)
			require.Equal(t, tc.stops, app.stops)
			requireAttached(t, appBoot, started, tc.wantAddr)
		})
	}
}

func TestAppBootReachesAnEngineWithAnOutageThroughItsHooksSocket(t *testing.T) {
	spec := pathsSpec(t, `{"socket":"/s/crowbar.sock"}`)
	spec.Env[boot.EnvLostStreams] = "2"
	appBoot := boot.NewAppBoot((&stubApp{}).launch)
	started, err := appBoot.Start(context.Background(), spec)
	require.NoError(t, err)
	requireAttached(t, appBoot, started, "unix:///s/crowbar.sock.hooks")
}
