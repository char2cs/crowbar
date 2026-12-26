package live_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/starter"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestLiveStartsAHostEngineWithItsOwnHome(t *testing.T) {
	tests := []struct {
		name    string
		tls     bool
		wantURL func(address string) bool
		wantTLS bool
	}{
		{name: "a tls host listens on the device port", tls: true, wantURL: func(url string) bool { return strings.HasPrefix(url, "https://127.0.0.1:") }, wantTLS: true},
		{name: "a plain host is reached on its engine address", wantURL: func(url string) bool { return strings.HasPrefix(url, "http://127.0.0.1:") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := liverig.NewLiveRig(t)
			ctx := context.Background()
			session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Hosts: []arrange.HostFixture{{Name: "far", TLS: tc.tls}}}))

			require.Len(t, rig.Specs, 2)
			require.NotEqual(t, rig.Specs[0].Home.Root, rig.Specs[1].Home.Root)
			require.Equal(t, "far", filepath.Base(filepath.Dir(rig.Specs[1].Home.Root)))
			require.Equal(t, tc.wantTLS, strings.HasPrefix(rig.Specs[1].Host, "tcp://0.0.0.0:"))
			require.Empty(t, rig.Specs[0].Host)
			url, err := session.Scope.ExpandText("${host.far.url}")
			require.NoError(t, err)
			require.True(t, tc.wantURL(url), url)
			code, err := session.Scope.ExpandText("${host.far.code}")
			require.NoError(t, err)
			require.Equal(t, "424242", code)
			require.Contains(t, session.Hosts, "far")

			require.NoError(t, session.Close(ctx))
			require.True(t, rig.Engines[0].Stopped)
			require.True(t, rig.Engines[1].Stopped)
			require.Empty(t, rig.Leftovers())
		})
	}
}

func TestLiveHostStartFailureIsNamedAndCleansUp(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	rig.FailAfter = 1
	_, err := live.NewLive(rig.Config()).Open(context.Background(), liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Hosts: []arrange.HostFixture{{Name: "far", TLS: true}}}))
	require.ErrorIs(t, err, starter.ErrStartFailed)
	require.ErrorContains(t, err, `"far"`)
	require.Empty(t, rig.Leftovers())
	require.True(t, rig.Engines[0].Stopped)
}

func developConfig(
	t *testing.T,
	rig *liverig.LiveRig,
	builds ...arrange.HostBuild,
) live.Config {
	t.Helper()
	cfg := rig.Config()
	cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V0: liverig.Tables()[daemon.V1], daemon.V1: liverig.Tables()[daemon.V1]})
	cfg.Builds = map[arrange.HostBuild]daemon.Binary{}
	for _, build := range builds {
		path := filepath.Join(t.TempDir(), string(build))
		require.NoError(t, os.WriteFile(path, []byte(liverig.CliScript), 0o700))
		cfg.Builds[build] = daemon.Binary{Path: path}
	}
	return cfg
}

func developJob(
	build arrange.HostBuild,
) verdict.Job {
	return liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Hosts: []arrange.HostFixture{{Name: "old", Build: build}}})
}

func TestLiveHostBootsTheDevelopBuildItNames(t *testing.T) {
	tests := []struct {
		name  string
		build arrange.HostBuild
	}{
		{name: "develop dev", build: arrange.BuildDevelopDev},
		{name: "develop release", build: arrange.BuildDevelopRelease},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := liverig.NewLiveRig(t)
			cfg := developConfig(t, rig, arrange.BuildDevelopDev, arrange.BuildDevelopRelease)

			session, err := live.NewLive(cfg).Open(context.Background(), developJob(tc.build))

			require.NoError(t, err)
			require.Len(t, rig.Specs, 2)
			require.Equal(t, cfg.Builds[tc.build].Path, rig.Specs[1].Binary.Path)
			require.Equal(t, daemon.V0, rig.Specs[1].Version)
			require.Equal(t, cfg.Binary.Path, rig.Specs[0].Binary.Path)
			require.Equal(t, daemon.V1, rig.Specs[0].Version)
			require.NoError(t, session.Close(context.Background()))
		})
	}
}

func TestLiveHostWithoutItsDevelopBuildFails(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	cfg := developConfig(t, rig, arrange.BuildDevelopDev)

	_, err := live.NewLive(cfg).Open(context.Background(), developJob(arrange.BuildDevelopRelease))

	require.ErrorIs(t, err, live.ErrNoBuild)
	require.Empty(t, rig.Leftovers())
}

func TestLiveEngineFixtureChoosesTheListeners(t *testing.T) {
	tests := []struct {
		name   string
		listen []condition.Listener
		device bool
	}{
		{name: "unix only", listen: []condition.Listener{condition.ListenerUnix}},
		{name: "tls adds the device listener", listen: []condition.Listener{condition.ListenerUnix, condition.ListenerTLS}, device: true},
		{name: "tcp adds the device listener", listen: []condition.Listener{condition.ListenerTCP}, device: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := liverig.NewLiveRig(t)
			session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Engine: &arrange.EngineFixture{Listen: tc.listen}}))
			require.Equal(t, tc.device, strings.HasPrefix(rig.Specs[0].Host, "tcp://0.0.0.0:"), rig.Specs[0].Host)
			require.NoError(t, session.Close(context.Background()))
		})
	}
}
