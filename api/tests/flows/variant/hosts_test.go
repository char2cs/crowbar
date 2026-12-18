package variant_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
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
			rig := newLiveRig(t)
			ctx := context.Background()
			session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Hosts: []scenario.HostFixture{{Name: "far", TLS: tc.tls}}}))

			require.Len(t, rig.specs, 2)
			require.NotEqual(t, rig.specs[0].Home.Root, rig.specs[1].Home.Root)
			require.Equal(t, "far", filepath.Base(filepath.Dir(rig.specs[1].Home.Root)))
			require.Equal(t, tc.wantTLS, strings.HasPrefix(rig.specs[1].Host, "tcp://0.0.0.0:"))
			require.Empty(t, rig.specs[0].Host)
			url, err := session.Scope.ExpandText("${host.far.url}")
			require.NoError(t, err)
			require.True(t, tc.wantURL(url), url)
			code, err := session.Scope.ExpandText("${host.far.code}")
			require.NoError(t, err)
			require.Equal(t, "424242", code)
			require.Contains(t, session.Hosts, "far")

			require.NoError(t, session.Close(ctx))
			require.True(t, rig.engines[0].stopped)
			require.True(t, rig.engines[1].stopped)
			require.Empty(t, rig.leftovers())
		})
	}
}

func TestLiveHostStartFailureIsNamedAndCleansUp(t *testing.T) {
	rig := newLiveRig(t)
	rig.failAfter = 1
	_, err := variant.NewLive(rig.config()).Open(context.Background(), liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Hosts: []scenario.HostFixture{{Name: "far", TLS: true}}}))
	require.ErrorIs(t, err, errBoom)
	require.ErrorContains(t, err, `"far"`)
	require.Empty(t, rig.leftovers())
	require.True(t, rig.engines[0].stopped)
}

func developConfig(
	t *testing.T,
	rig *liveRig,
	builds ...scenario.HostBuild,
) variant.Config {
	t.Helper()
	cfg := rig.config()
	cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V0: tables()[daemon.V1], daemon.V1: tables()[daemon.V1]})
	cfg.Builds = map[scenario.HostBuild]daemon.Binary{}
	for _, build := range builds {
		path := filepath.Join(t.TempDir(), string(build))
		require.NoError(t, os.WriteFile(path, []byte(cliScript), 0o700))
		cfg.Builds[build] = daemon.Binary{Path: path}
	}
	return cfg
}

func developJob(
	build scenario.HostBuild,
) variant.Job {
	return liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Hosts: []scenario.HostFixture{{Name: "old", Build: build}}})
}

func TestLiveHostBootsTheDevelopBuildItNames(t *testing.T) {
	tests := []struct {
		name  string
		build scenario.HostBuild
	}{
		{name: "develop dev", build: scenario.BuildDevelopDev},
		{name: "develop release", build: scenario.BuildDevelopRelease},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newLiveRig(t)
			cfg := developConfig(t, rig, scenario.BuildDevelopDev, scenario.BuildDevelopRelease)

			session, err := variant.NewLive(cfg).Open(context.Background(), developJob(tc.build))

			require.NoError(t, err)
			require.Len(t, rig.specs, 2)
			require.Equal(t, cfg.Builds[tc.build].Path, rig.specs[1].Binary.Path)
			require.Equal(t, daemon.V0, rig.specs[1].Version)
			require.Equal(t, cfg.Binary.Path, rig.specs[0].Binary.Path)
			require.Equal(t, daemon.V1, rig.specs[0].Version)
			require.NoError(t, session.Close(context.Background()))
		})
	}
}

func TestLiveHostWithoutItsDevelopBuildFails(t *testing.T) {
	rig := newLiveRig(t)
	cfg := developConfig(t, rig, scenario.BuildDevelopDev)

	_, err := variant.NewLive(cfg).Open(context.Background(), developJob(scenario.BuildDevelopRelease))

	require.ErrorIs(t, err, variant.ErrNoBuild)
	require.Empty(t, rig.leftovers())
}

func TestLiveEngineFixtureChoosesTheListeners(t *testing.T) {
	tests := []struct {
		name   string
		listen []scenario.Listener
		device bool
	}{
		{name: "unix only", listen: []scenario.Listener{scenario.ListenerUnix}},
		{name: "tls adds the device listener", listen: []scenario.Listener{scenario.ListenerUnix, scenario.ListenerTLS}, device: true},
		{name: "tcp adds the device listener", listen: []scenario.Listener{scenario.ListenerTCP}, device: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newLiveRig(t)
			session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Engine: &scenario.EngineFixture{Listen: tc.listen}}))
			require.Equal(t, tc.device, strings.HasPrefix(rig.specs[0].Host, "tcp://0.0.0.0:"), rig.specs[0].Host)
			require.NoError(t, session.Close(context.Background()))
		})
	}
}
