package live_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	domainprovider "github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestLiveOpenWiresAndClosesASession(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Space: "main"}))
	require.Equal(t, daemon.V1, session.Version)
	require.Equal(t, "main", filepath.Base(session.Root))
	require.Equal(t, "spaces", filepath.Base(filepath.Dir(session.Root)))
	require.NoError(t, session.Health.WaitHealthy(ctx))
	require.NoError(t, session.Close(ctx))
	require.True(t, rig.Engines[0].Stopped)
	require.Empty(t, rig.Leftovers())
	require.Contains(t, rig.Seen(), "pair")
}

func TestLiveCloseReportsAnEngineStopFailure(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	rig.StopErr = domainprovider.ErrProviderEscaped
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))

	require.ErrorIs(t, session.Close(context.Background()), domainprovider.ErrProviderEscaped)
}

func TestLiveSessionLinkAndExtensionControls(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, session.Extensions.Toggler.Disable(ctx, "git"))
	require.NoError(t, session.Extensions.Toggler.Enable(ctx, "git"))
	require.NoError(t, session.Extensions.Crasher.Crash(ctx, "sample"))
	require.NoError(t, session.Extensions.Reinstaller.Uninstall(ctx, "sample"))
	require.NoError(t, session.Extensions.Reinstaller.Install(ctx, "sample"))
	require.Subset(t, rig.Seen(), []string{"disable:git", "enable:git", "crash:sample"})
	require.NoError(t, session.Close(ctx))
}

func TestLiveExtensionControlFailures(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	cfg := rig.Config()
	cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V1: {
		refuse.ActionPairRedeem: {Method: "POST", Path: "/pair"},
		refuse.ActionStreamOpen: {Method: "GET", Path: "/stream"},
	}})
	ctx := context.Background()
	session, err := live.NewLive(cfg).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	require.ErrorIs(t, session.Extensions.Toggler.Disable(ctx, "git"), binding.ErrUnknownAction)
	require.NoError(t, session.Close(ctx))
}

func TestLiveProviderScriptReachesTheEngineEnvironment(t *testing.T) {
	tests := []struct {
		name    string
		variant condition.Variant
		want    string
	}{
		{name: "declared provider", variant: condition.VariantSteady, want: "scripted.yaml"},
		{name: "provider-hang swaps in the hang script", variant: condition.VariantProviderHang, want: "hang.yaml"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := liverig.NewLiveRig(t)
			session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, tc.variant, arrange.Fixture{Provider: "scripted"}))
			scriptPath := rig.Specs[0].Env[fake.EnvScript]
			require.Equal(t, tc.want, filepath.Base(scriptPath))
			require.Equal(t, filepath.Join(filepath.Dir(scriptPath), "claude-home"), rig.Specs[0].Env[sandbox.EnvClaudeConfig])
			require.NoError(t, session.Close(context.Background()))
		})
	}
}

func dirNames(
	t *testing.T,
	dir string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func requireProvidersResolveTo(
	t *testing.T,
	path string,
	want func(name string) string,
) {
	t.Helper()
	t.Setenv("PATH", path)
	for _, name := range domainprovider.CLIs() {
		resolved, err := exec.LookPath(name)
		require.NoError(t, err)
		require.Equal(t, want(name), resolved)
	}
}

func TestLiveMissingCLIIsRemovedFromTheEnginePath(t *testing.T) {
	fakes := t.TempDir()
	for _, name := range []string{"claude", "codex"} {
		require.NoError(t, os.WriteFile(filepath.Join(fakes, name), []byte("#!/bin/sh\n"), 0o700))
	}
	t.Setenv("CROWBAR_FLOWS_FAKES", fakes)
	t.Setenv("PATH", t.TempDir())
	tests := []struct {
		name  string
		given []arrange.Fixture
		want  []string
	}{
		{name: "nothing missing", given: nil, want: []string{"claude", "codex"}},
		{name: "claude missing", given: []arrange.Fixture{{MissingCLI: "claude"}}, want: []string{"codex"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := liverig.NewLiveRig(t)
			session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, tc.given...))
			require.Equal(t, tc.want, dirNames(t, filepath.SplitList(rig.Specs[0].Env[sandbox.EnvPath])[0]))
			require.NoError(t, session.Close(context.Background()))
		})
	}
}

func hostAndFakeProviders(
	t *testing.T,
) (
	fakes string,
) {
	t.Helper()
	root := t.TempDir()
	fakes, host := filepath.Join(root, "fakes"), filepath.Join(root, "host")
	for _, dir := range []string{fakes, host} {
		require.NoError(t, os.MkdirAll(dir, 0o700))
		for _, name := range domainprovider.CLIs() {
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700))
		}
	}
	t.Setenv("CROWBAR_FLOWS_FAKES", fakes)
	t.Setenv("PATH", host)
	return fakes
}

func TestLiveEngineOnlyResolvesFakeProviders(t *testing.T) {
	fakes := hostAndFakeProviders(t)
	rig := liverig.NewLiveRig(t)
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.Equal(t, fakes, rig.Specs[0].Fakes)
	requireProvidersResolveTo(t, rig.Specs[0].Env[sandbox.EnvPath], func(name string) string { return filepath.Join(fakes, name) })
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveRealScenarioKeepsTheHostPath(t *testing.T) {
	hostAndFakeProviders(t)
	rig := liverig.NewLiveRig(t)
	job := liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady)
	job.Scenario.Tags = []kind.Tag{kind.TagReal}
	session := rig.Open(t, job)
	require.Empty(t, rig.Specs[0].Fakes)
	require.NotContains(t, rig.Specs[0].Env, sandbox.EnvPath)
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveKeepPreservesTheEngineLogAndStreamCapture(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, session.Keep())
	kept := filepath.Join(rig.Artifact, "UF-THR-03-api-steady-1")
	log, err := os.ReadFile(filepath.Join(kept, "engine.log"))
	require.NoError(t, err)
	require.Equal(t, "engine log", string(log))
	require.FileExists(t, filepath.Join(kept, "stream.jsonl"))
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveKeepPreservesTheShellLog(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	cfg := rig.Config()
	cfg.Launch = func(
		_ context.Context,
		_ map[string]string,
		home sandbox.Home,
	) (
		desk.Shell,
		func(context.Context) error,
		error,
	) {
		log := filepath.Join(home.Logs, "shell.log")
		stop := func(context.Context) error { return nil }
		return desk.Shell{Log: log}, stop, os.WriteFile(log, []byte("shell log"), 0o600)
	}
	session, err := live.NewLive(cfg).Open(context.Background(), liverig.LiveJob(kind.SurfaceShell, condition.VariantSteady))
	require.NoError(t, err)
	require.NoError(t, session.Keep())
	log, err := os.ReadFile(filepath.Join(rig.Artifact, "UF-THR-03-shell-steady-1", "shell.log"))
	require.NoError(t, err)
	require.Equal(t, "shell log", string(log))
	require.NoError(t, session.Close(context.Background()))
}

const (
	appPaths = "#!/bin/sh\n" +
		"if [ \"$1\" = paths ]; then\n" +
		"  printf '{\"home\":\"%s/.crowbar\",\"socket\":\"%s/.crowbar/crowbar.sock\"}' \"$HOME\" \"$HOME\"\n" +
		"  exit 0\n" +
		"fi\n"
	appHealth = `{"data":{"status":"ok","pid":%d}}`
	appPID    = 4242
)

type fakeApp struct {
	daemon  http.Handler
	silent  bool
	err     error
	env     map[string]string
	seen    func() []string
	atStart []string
	starts  int
	stops   int
	pid     atomic.Int64
}

func (a *fakeApp) launch(
	ctx context.Context,
	env map[string]string,
	home sandbox.Home,
) (
	desk.Shell,
	func(context.Context) error,
	error,
) {
	a.starts++
	a.env, a.atStart = env, a.seen()
	if a.err != nil {
		return desk.Shell{}, nil, a.err
	}
	socket := filepath.Join(home.Crowbar, "crowbar.sock")
	if err := os.MkdirAll(home.Crowbar, 0o700); err != nil {
		return desk.Shell{}, nil, err
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "unix", socket)
	if err != nil {
		return desk.Shell{}, nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/", a.daemon)
	mux.HandleFunc("GET /v1/health", func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		if !a.silent {
			_, _ = fmt.Fprintf(w, appHealth, a.pid.Load())
		}
	})
	hooks, err := (&net.ListenConfig{}).Listen(ctx, "unix", socket+".hooks")
	if err != nil {
		return desk.Shell{}, nil, err
	}
	server := &http.Server{Handler: mux, ReadHeaderTimeout: time.Second}
	go func() { _ = server.Serve(listener) }()
	go func() { _ = server.Serve(hooks) }()
	stop := func(context.Context) error {
		a.stops++
		return server.Close()
	}
	return desk.Shell{Restarter: fakerig.New()}, stop, nil
}

func appRig(
	t *testing.T,
) (
	rig *liverig.LiveRig,
	cfg live.Config,
	app *fakeApp,
) {
	t.Helper()
	rig = liverig.NewLiveRig(t)
	short, err := os.MkdirTemp("", "a")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(short)) })
	rig.Scratch = short
	cfg = rig.Config()
	require.NoError(t, os.WriteFile(cfg.Binary.Path, []byte(appPaths+liverig.CliScript[len("#!/bin/sh\n"):]), 0o700))
	app = &fakeApp{daemon: rig.Serve(), seen: rig.Seen}
	app.pid.Store(appPID)
	cfg.Launch = app.launch
	return rig, cfg, app
}

func appOwnedJob(
	surface kind.Surface,
) verdict.Job {
	return liverig.LiveJob(
		surface,
		condition.VariantSteady,
		arrange.Fixture{Engine: &arrange.EngineFixture{Owner: arrange.OwnerApp}},
		arrange.Fixture{Provider: "scripted"},
		arrange.Fixture{Space: "main"},
	)
}

func TestLiveLeavesTheEngineToTheAppThatOwnsIt(t *testing.T) {
	ctx := context.Background()
	rig, cfg, app := appRig(t)
	session, err := live.NewLive(cfg).Open(ctx, appOwnedJob(kind.SurfaceShell))
	require.NoError(t, err)
	require.Empty(t, rig.Engines)
	require.Equal(t, 1, app.starts)
	require.NotContains(t, strings.Join(app.atStart, " "), "space:main=")
	require.Contains(t, strings.Join(rig.Seen(), " "), "space:main=")
	require.NotEmpty(t, app.env[fake.EnvScript])
	require.NotEmpty(t, app.env[sandbox.EnvClaudeConfig])
	require.NotContains(t, app.env, sandbox.EnvPath)
	require.NotNil(t, session.Shell.Restarter)
	require.NoError(t, session.Health.WaitHealthy(ctx))
	require.NoError(t, session.Close(ctx))
	require.Equal(t, 1, app.stops)
}

func TestLiveRefusesEngineFaultsOnAnAppOwnedEngine(t *testing.T) {
	tests := []condition.Fault{
		{Kind: condition.FaultRestart},
		{Kind: condition.FaultCorruptLedger, On: "chat"},
	}
	for _, tc := range tests {
		t.Run(tc.Kind, func(t *testing.T) {
			ctx := context.Background()
			_, cfg, app := appRig(t)
			session, err := live.NewLive(cfg).Open(ctx, appOwnedJob(kind.SurfaceShell))
			require.NoError(t, err)
			require.ErrorIs(t, session.Faults.Inject(ctx, tc), fault.ErrAppOwnedEngine)
			require.Equal(t, 1, app.starts)
			require.Zero(t, app.stops)
			require.NoError(t, session.Close(ctx))
		})
	}
}

func TestLiveKillsTheDaemonOfAnAppOwnedEngineAndLeavesTheAppToRestartIt(t *testing.T) {
	ctx := context.Background()
	victim := exec.CommandContext(ctx, "/bin/sleep", "60")
	require.NoError(t, victim.Start())
	_, cfg, app := appRig(t)
	app.pid.Store(int64(victim.Process.Pid))
	died := make(chan error, 1)
	go func() {
		err := victim.Wait()
		app.pid.Store(appPID)
		died <- err
	}()
	session, err := live.NewLive(cfg).Open(ctx, appOwnedJob(kind.SurfaceShell))
	require.NoError(t, err)
	require.NoError(t, session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultKill9}))
	require.ErrorContains(t, <-died, "signal: killed")
	require.Equal(t, 1, app.starts)
	require.Zero(t, app.stops)
	require.NoError(t, session.Close(ctx))
}

func TestLiveStartsItsOwnEngineOutsideTheShell(t *testing.T) {
	ctx := context.Background()
	rig, cfg, app := appRig(t)
	session, err := live.NewLive(cfg).Open(ctx, appOwnedJob(kind.SurfaceAPI))
	require.NoError(t, err)
	require.Len(t, rig.Engines, 1)
	require.Zero(t, app.starts)
	require.NoError(t, session.Close(ctx))
}

func TestLiveReportsAnAppOwnedEngineThatNeverComesUp(t *testing.T) {
	errLaunch := errors.New("no window")
	tests := []struct {
		name    string
		spoil   func(app *fakeApp)
		wantErr error
		stops   int
	}{
		{name: "the app does not launch", spoil: func(app *fakeApp) { app.err = errLaunch }, wantErr: errLaunch},
		{name: "the daemon never answers", spoil: func(app *fakeApp) { app.silent = true }, wantErr: context.DeadlineExceeded, stops: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig, cfg, app := appRig(t)
			cfg.Timeouts.Health = 200 * time.Millisecond
			tc.spoil(app)
			_, err := live.NewLive(cfg).Open(context.Background(), appOwnedJob(kind.SurfaceShell))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.stops, app.stops)
			require.Empty(t, rig.Leftovers())
		})
	}
}

type openFailure struct {
	name       string
	startErr   error
	noBindings bool
	job        verdict.Job
	wantErr    error
}

func checkOpenFailure(
	t *testing.T,
	tc openFailure,
) {
	t.Helper()
	rig := liverig.NewLiveRig(t)
	rig.StartErr = tc.startErr
	cfg := rig.Config()
	if tc.noBindings {
		cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{})
	}
	_, err := live.NewLive(cfg).Open(context.Background(), tc.job)
	require.ErrorIs(t, err, tc.wantErr)
	require.Empty(t, rig.Leftovers())
	for _, started := range rig.Engines {
		require.True(t, started.Stopped)
	}
}

func TestLiveOpenFailuresCleanUpTheWorkdir(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []openFailure{
		{name: "engine fails to start", startErr: errBoom, job: liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady), wantErr: errBoom},
		{name: "unknown space fixture", job: liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Space: "absent"}), wantErr: os.ErrNotExist},
		{name: "no shell to drive", job: liverig.LiveJob(kind.SurfaceShell, condition.VariantSteady), wantErr: verdict.ErrSkipped},
		{name: "pairing has no route", noBindings: true, job: liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady), wantErr: binding.ErrUnknownAction},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkOpenFailure(t, tc)
		})
	}
}

type recordingMounter struct {
	err      error
	mounted  []string
	released int
	armed    int
}

func (m *recordingMounter) Mount(
	_ context.Context,
	dir string,
) (
	func(context.Context) error,
	func(),
	error,
) {
	if m.err != nil {
		return nil, nil, m.err
	}
	m.mounted = append(m.mounted, dir)
	return m.release, m.arm, nil
}

func (m *recordingMounter) arm() {
	m.armed++
}

func (m *recordingMounter) release(
	context.Context,
) error {
	m.released++
	return nil
}

type mountCase struct {
	name    string
	variant condition.Variant
	diskHit int
	slowHit int
}

func checkMounts(
	t *testing.T,
	tc mountCase,
) {
	t.Helper()
	rig := liverig.NewLiveRig(t)
	disk, slow := &recordingMounter{}, &recordingMounter{}
	cfg := rig.Config()
	cfg.DiskFull, cfg.SlowFS = disk, slow
	ctx := context.Background()
	session, err := live.NewLive(cfg).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, tc.variant))
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
	require.Len(t, disk.mounted, tc.diskHit)
	require.Len(t, slow.mounted, tc.slowHit)
	require.Equal(t, tc.diskHit, disk.released)
	require.Equal(t, tc.slowHit, slow.released)
	require.Equal(t, tc.slowHit, slow.armed)
	require.Equal(t, tc.diskHit, disk.armed)
	require.Equal(t, sandbox.LaunchDir, rig.Specs[0].Dir)
	require.Empty(t, rig.Leftovers())
}

func TestLiveMountsTheVolumeForItsVariantOnly(t *testing.T) {
	tests := []mountCase{
		{name: "steady mounts nothing", variant: condition.VariantSteady},
		{name: "disk-full", variant: condition.VariantDiskFull, diskHit: 1},
		{name: "slow-fs", variant: condition.VariantSlowFS, slowHit: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkMounts(t, tc)
		})
	}
}

func TestLiveUnavailableVolumeSkipsTheCase(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	cfg := rig.Config()
	cfg.DiskFull = &recordingMounter{err: errors.Join(verdict.ErrSkipped, mount.ErrMountDenied)}
	_, err := live.NewLive(cfg).Open(context.Background(), liverig.LiveJob(kind.SurfaceAPI, condition.VariantDiskFull))
	require.ErrorIs(t, err, verdict.ErrSkipped)
	require.Empty(t, rig.Leftovers())
	require.Empty(t, rig.Engines)
}

type shellRecorder struct {
	envs  []map[string]string
	stops int
}

func (s *shellRecorder) launch(
	_ context.Context,
	env map[string]string,
	_ sandbox.Home,
) (
	desk.Shell,
	func(context.Context) error,
	error,
) {
	s.envs = append(s.envs, env)
	return desk.Shell{Restarter: fakerig.New()}, s.stop, nil
}

func (s *shellRecorder) stop(
	context.Context,
) error {
	s.stops++
	return nil
}

type launchCase struct {
	name    string
	surface kind.Surface
	launch  int
}

func checkLaunch(
	t *testing.T,
	tc launchCase,
) {
	t.Helper()
	rig := liverig.NewLiveRig(t)
	recorder := &shellRecorder{}
	cfg := rig.Config()
	cfg.Launch = recorder.launch
	ctx := context.Background()
	session, err := live.NewLive(cfg).Open(ctx, liverig.LiveJob(tc.surface, condition.VariantSteady))
	require.NoError(t, err)
	require.Equal(t, tc.launch != 0, session.Shell.Restarter != nil)
	require.NoError(t, session.Close(ctx))
	require.Len(t, recorder.envs, tc.launch)
	require.Equal(t, tc.launch, recorder.stops)
	for _, env := range recorder.envs {
		require.Empty(t, env)
	}
}

func TestLiveLaunchesTheShellOnShellSurfaces(t *testing.T) {
	tests := []launchCase{
		{name: "shell", surface: kind.SurfaceShell, launch: 1},
		{name: "pane", surface: kind.SurfacePane, launch: 1},
		{name: "api", surface: kind.SurfaceAPI},
		{name: "cli", surface: kind.SurfaceCLI},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkLaunch(t, tc)
		})
	}
}

func TestLiveRegistersTheGivenSpacesBeforeTheShellLaunches(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	var seenAtLaunch []string
	cfg := rig.Config()
	cfg.Launch = func(
		context.Context,
		map[string]string,
		sandbox.Home,
	) (
		desk.Shell,
		func(context.Context) error,
		error,
	) {
		seenAtLaunch = rig.Seen()
		return desk.Shell{Restarter: fakerig.New()}, func(context.Context) error { return nil }, nil
	}
	given := arrange.Fixture{Space: "main"}
	_, err := live.NewLive(cfg).Open(context.Background(), liverig.LiveJob(kind.SurfaceShell, condition.VariantSteady, given))
	require.NoError(t, err)
	require.Contains(t, strings.Join(seenAtLaunch, " "), "space:main=")
}

func TestLiveCreatesTheGivenThreadsInTheFirstSpace(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	job := liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Space: "main"}, arrange.Fixture{Thread: "seed"})
	_, err := live.NewLive(rig.Config()).Open(context.Background(), job)
	require.NoError(t, err)
	require.Regexp(t, `thread:id-main:claude:[0-9a-f-]{36}`, strings.Join(rig.Seen(), " "))
}

func TestLiveRefusesAThreadWithoutASpace(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	job := liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Thread: "seed"})
	_, err := live.NewLive(rig.Config()).Open(context.Background(), job)
	require.ErrorIs(t, err, live.ErrThreadNeedsSpace)
}
