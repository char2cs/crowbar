package variant_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const cliScript = `#!/bin/sh
case "$1" in
  pair) echo "Pairing code 424242" ;;
  ext)
    echo "$@" >> "$HOME/ext.log"
    if [ "$3" = broken ]; then exit 3; fi ;;
esac
`

type stubEngine struct {
	address   string
	stopped   bool
	healthErr error
	stopErr   error
	probes    int
}

func (e *stubEngine) PID() int {
	return 1
}

func (e *stubEngine) WaitHealthy(
	context.Context,
) error {
	e.probes++
	if e.probes > 1 {
		return e.healthErr
	}
	return nil
}

func (e *stubEngine) Stop(
	context.Context,
) error {
	e.stopped = true
	return e.stopErr
}

func (e *stubEngine) Address() string {
	return e.address
}

const (
	routeEnable  = "enable:"
	routeDisable = "disable:"
	routeApprove = "approve:"
)

func extensionRoutePrefixes() []string {
	return []string{routeEnable, routeDisable, routeApprove}
}

type liveRig struct {
	t         *testing.T
	scratch   string
	fixtures  string
	testdata  string
	artifact  string
	address   string
	successor *liveRig
	startErr  error
	failAfter int
	health    error
	stopErr   error
	refuse    bool
	envelope  bool
	mu        sync.Mutex
	engines   []*stubEngine
	specs     []engine.Spec
	routes    []string
}

func (r *liveRig) start(
	_ context.Context,
	spec engine.Spec,
) (
	started boot.Engine,
	err error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.specs = append(r.specs, spec)
	if r.startErr != nil {
		return nil, r.startErr
	}
	if r.failAfter > 0 && len(r.specs) > r.failAfter {
		return nil, errBoom
	}
	require.NoError(r.t, os.WriteFile(spec.Home.LogPath(), []byte("engine log"), 0o600))
	stub := &stubEngine{address: r.address, healthErr: r.health, stopErr: r.stopErr}
	if r.successor != nil && len(r.engines) > 0 {
		stub.address = r.successor.address
	}
	r.engines = append(r.engines, stub)
	started = stub
	return started, nil
}

func (r *liveRig) route(
	path string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.routes = append(r.routes, path)
}

func (r *liveRig) pairings() []string {
	return slices.DeleteFunc(r.seen(), func(route string) bool { return route != "pair" })
}

func (r *liveRig) seen() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.routes...)
}

func (r *liveRig) extensionRoutes() []string {
	return slices.DeleteFunc(r.seen(), func(route string) bool {
		return !slices.ContainsFunc(extensionRoutePrefixes(), func(prefix string) bool {
			return strings.HasPrefix(route, prefix)
		})
	})
}

func (r *liveRig) check(
	err error,
) {
	closed := websocket.IsCloseError(err, websocket.CloseAbnormalClosure, websocket.CloseGoingAway) ||
		errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, net.ErrClosed)
	if err != nil && !closed {
		r.t.Errorf("stub server: %v", err)
	}
}

func (r *liveRig) reply(
	w http.ResponseWriter,
	body string,
) {
	_, err := w.Write([]byte(body))
	r.check(err)
}

func (r *liveRig) servePair(
	w http.ResponseWriter,
	_ *http.Request,
) {
	r.route("pair")
	r.mu.Lock()
	refused := r.refuse
	r.mu.Unlock()
	if refused {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	r.reply(w, `{"data":{"token":"tok","clientId":"cid"}}`)
}

func (r *liveRig) serveExtension(
	w http.ResponseWriter,
	req *http.Request,
) {
	r.route(req.PathValue("verb") + ":" + req.PathValue("id"))
	if req.PathValue("id") == "broken" {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	r.reply(w, `{"data":{}}`)
}

func (r *liveRig) servePermissions(
	w http.ResponseWriter,
	_ *http.Request,
) {
	r.reply(w, `{"data":[{"extension":"workflow","capability":"mcp","state":"needs-approval"},{"extension":"workflow","capability":"secret","state":"approved"},{"extension":"forge","capability":"mcp","state":"needs-approval"}]}`)
}

func (r *liveRig) serveApproval(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	r.check(json.NewDecoder(req.Body).Decode(&body))
	r.route(routeApprove + body["extension"] + ":" + body["grant"])
	r.reply(w, `{"data":{}}`)
}

func (r *liveRig) serveSpace(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	r.check(json.NewDecoder(req.Body).Decode(&body))
	r.route("space:" + body["name"] + "=" + body["path"])
	if r.envelope {
		r.reply(w, `{"data":{"operation":{"projectId":"id-`+body["name"]+`"}}}`)
		return
	}
	r.reply(w, `{"data":{"id":"id-`+body["name"]+`","name":"`+body["name"]+`","root":"`+body["path"]+`"}}`)
}

func (r *liveRig) serveThread(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	r.check(json.NewDecoder(req.Body).Decode(&body))
	r.route("thread:" + req.PathValue("space") + ":" + body["provider"] + ":" + body["id"])
	r.reply(w, `{"data":{"id":"`+body["id"]+`"}}`)
}

func (r *liveRig) serveStream(
	w http.ResponseWriter,
	req *http.Request,
) {
	upgrader := websocket.Upgrader{}
	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	defer func() { r.check(conn.Close()) }()
	r.check(conn.WriteJSON(map[string]string{"event": "ready"}))
	if r.envelope {
		r.check(conn.WriteJSON(map[string]string{"t": "entity", "kind": "project"}))
	}
	r.drain(conn)
}

func (r *liveRig) drain(
	conn *websocket.Conn,
) {
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return
		}
		r.route("stream:" + string(message))
	}
}

func (r *liveRig) serve() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /pair", r.servePair)
	mux.HandleFunc("POST /spaces", r.serveSpace)
	mux.HandleFunc("POST /spaces/{space}/threads", r.serveThread)
	mux.HandleFunc("POST /ext/{id}/{verb}", r.serveExtension)
	mux.HandleFunc("GET /permissions", r.servePermissions)
	mux.HandleFunc("POST /permissions", r.serveApproval)
	mux.HandleFunc("GET /stream", r.serveStream)
	return mux
}

func tables() map[daemon.APIVersion]binding.Table {
	table := binding.Table{
		variant.ActionPairRedeem:        {Method: "POST", Path: "/pair"},
		variant.ActionSpaceCreate:       {Method: "POST", Path: "/spaces"},
		variant.ActionThreadCreate:      {Method: "POST", Path: "/spaces/{projectId}/threads"},
		variant.ActionStreamOpen:        {Method: "GET", Path: "/stream"},
		variant.ActionExtensionDisable:  {Method: "POST", Path: "/ext/{id}/disable"},
		variant.ActionExtensionEnable:   {Method: "POST", Path: "/ext/{id}/enable"},
		variant.ActionExtensionCrash:    {Method: "POST", Path: "/ext/{id}/crash"},
		variant.ActionPermissionList:    {Method: "GET", Path: "/permissions"},
		variant.ActionPermissionApprove: {Method: "POST", Path: "/permissions"},
	}
	return map[daemon.APIVersion]binding.Table{daemon.V1: table}
}

func newLiveRig(
	t *testing.T,
) (
	rig *liveRig,
) {
	t.Helper()
	root := t.TempDir()
	rig = &liveRig{
		t:        t,
		scratch:  filepath.Join(root, "scratch"),
		fixtures: filepath.Join(root, "fixtures"),
		testdata: filepath.Join(root, "testdata"),
		artifact: filepath.Join(root, "artifacts"),
	}
	require.NoError(t, os.MkdirAll(rig.scratch, 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(rig.fixtures, "spaces", "main"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(rig.fixtures, "providers"), 0o700))
	for _, name := range []string{"scripted", "hang"} {
		require.NoError(t, os.WriteFile(filepath.Join(rig.fixtures, "providers", name+".yaml"), []byte("steps: []\n"), 0o600))
	}
	server := httptest.NewServer(rig.serve())
	t.Cleanup(server.Close)
	rig.address = server.URL
	return rig
}

func (r *liveRig) config() variant.Config {
	binary := filepath.Join(r.t.TempDir(), "crowbar")
	require.NoError(r.t, os.WriteFile(binary, []byte(cliScript), 0o700))
	return variant.Config{
		Binary:    daemon.Binary{Path: binary},
		Version:   daemon.V1,
		Timeouts:  engine.DefaultTimeouts(),
		Scratch:   r.scratch,
		Fixtures:  r.fixtures,
		Testdata:  r.testdata,
		Artifacts: stage.Artifacts{Dir: r.artifact},
		Resolver:  binding.New(tables()),
		Start:     r.start,
		Launch:    noLauncher,
	}
}

func (r *liveRig) leftovers() (
	names []string,
) {
	entries, err := os.ReadDir(r.scratch)
	require.NoError(r.t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (r *liveRig) open(
	t *testing.T,
	job variant.Job,
) variant.Session {
	t.Helper()
	session, err := variant.NewLive(r.config()).Open(context.Background(), job)
	require.NoError(t, err)
	return session
}

func liveJob(
	surface scenario.Surface,
	name scenario.Variant,
	given ...scenario.Fixture,
) variant.Job {
	return variant.Job{
		Case:       variant.Case{ID: "UF-THR-03", Surface: surface, Variant: name},
		Scenario:   scenario.Scenario{ID: "UF-THR-03", Given: given},
		Repetition: 1,
	}
}

func TestLiveOpenWiresAndClosesASession(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Space: "main"}))
	require.Equal(t, daemon.V1, session.Version)
	require.Equal(t, "main", filepath.Base(session.Root))
	require.Equal(t, "spaces", filepath.Base(filepath.Dir(session.Root)))
	require.NoError(t, session.Health.WaitHealthy(ctx))
	require.NoError(t, session.Close(ctx))
	require.True(t, rig.engines[0].stopped)
	require.Empty(t, rig.leftovers())
	require.Contains(t, rig.seen(), "pair")
}

func TestLiveCloseReportsAnEngineStopFailure(t *testing.T) {
	rig := newLiveRig(t)
	rig.stopErr = provider.ErrProviderEscaped
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))

	require.ErrorIs(t, session.Close(context.Background()), provider.ErrProviderEscaped)
}

func TestLiveSessionLinkAndExtensionControls(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, session.Extensions.Toggler.Disable(ctx, "git"))
	require.NoError(t, session.Extensions.Toggler.Enable(ctx, "git"))
	require.NoError(t, session.Extensions.Crasher.Crash(ctx, "sample"))
	require.NoError(t, session.Extensions.Reinstaller.Uninstall(ctx, "sample"))
	require.NoError(t, session.Extensions.Reinstaller.Install(ctx, "sample"))
	require.Subset(t, rig.seen(), []string{"disable:git", "enable:git", "crash:sample"})
	require.NoError(t, session.Close(ctx))
}

func TestLiveExtensionControlFailures(t *testing.T) {
	rig := newLiveRig(t)
	cfg := rig.config()
	cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V1: {
		variant.ActionPairRedeem: {Method: "POST", Path: "/pair"},
		variant.ActionStreamOpen: {Method: "GET", Path: "/stream"},
	}})
	ctx := context.Background()
	session, err := variant.NewLive(cfg).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	require.ErrorIs(t, session.Extensions.Toggler.Disable(ctx, "git"), binding.ErrUnknownAction)
	require.NoError(t, session.Close(ctx))
}

func TestLiveProviderScriptReachesTheEngineEnvironment(t *testing.T) {
	tests := []struct {
		name    string
		variant scenario.Variant
		want    string
	}{
		{name: "declared provider", variant: scenario.VariantSteady, want: "scripted.yaml"},
		{name: "provider-hang swaps in the hang script", variant: scenario.VariantProviderHang, want: "hang.yaml"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newLiveRig(t)
			session := rig.open(t, liveJob(scenario.SurfaceAPI, tc.variant, scenario.Fixture{Provider: "scripted"}))
			scriptPath := rig.specs[0].Env[script.EnvScript]
			require.Equal(t, tc.want, filepath.Base(scriptPath))
			require.Equal(t, filepath.Join(filepath.Dir(scriptPath), "claude-home"), rig.specs[0].Env[sandbox.EnvClaudeConfig])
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
	for _, name := range provider.ProviderCLIs() {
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
		given []scenario.Fixture
		want  []string
	}{
		{name: "nothing missing", given: nil, want: []string{"claude", "codex"}},
		{name: "claude missing", given: []scenario.Fixture{{MissingCLI: "claude"}}, want: []string{"codex"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newLiveRig(t)
			session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady, tc.given...))
			require.Equal(t, tc.want, dirNames(t, filepath.SplitList(rig.specs[0].Env[sandbox.EnvPath])[0]))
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
		for _, name := range provider.ProviderCLIs() {
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700))
		}
	}
	t.Setenv("CROWBAR_FLOWS_FAKES", fakes)
	t.Setenv("PATH", host)
	return fakes
}

func TestLiveEngineOnlyResolvesFakeProviders(t *testing.T) {
	fakes := hostAndFakeProviders(t)
	rig := newLiveRig(t)
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.Equal(t, fakes, rig.specs[0].Fakes)
	requireProvidersResolveTo(t, rig.specs[0].Env[sandbox.EnvPath], func(name string) string { return filepath.Join(fakes, name) })
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveRealScenarioKeepsTheHostPath(t *testing.T) {
	hostAndFakeProviders(t)
	rig := newLiveRig(t)
	job := liveJob(scenario.SurfaceAPI, scenario.VariantSteady)
	job.Scenario.Tags = []scenario.Tag{scenario.TagReal}
	session := rig.open(t, job)
	require.Empty(t, rig.specs[0].Fakes)
	require.NotContains(t, rig.specs[0].Env, sandbox.EnvPath)
	require.NoError(t, session.Close(context.Background()))
}

func TestLiveKeepPreservesTheEngineLogAndStreamCapture(t *testing.T) {
	rig := newLiveRig(t)
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, session.Keep())
	kept := filepath.Join(rig.artifact, "UF-THR-03-api-steady-1")
	log, err := os.ReadFile(filepath.Join(kept, "engine.log"))
	require.NoError(t, err)
	require.Equal(t, "engine log", string(log))
	require.FileExists(t, filepath.Join(kept, "stream.jsonl"))
	require.NoError(t, session.Close(context.Background()))
}

type openFailure struct {
	name       string
	startErr   error
	noBindings bool
	job        variant.Job
	wantErr    error
}

func checkOpenFailure(
	t *testing.T,
	tc openFailure,
) {
	t.Helper()
	rig := newLiveRig(t)
	rig.startErr = tc.startErr
	cfg := rig.config()
	if tc.noBindings {
		cfg.Resolver = binding.New(map[daemon.APIVersion]binding.Table{})
	}
	_, err := variant.NewLive(cfg).Open(context.Background(), tc.job)
	require.ErrorIs(t, err, tc.wantErr)
	require.Empty(t, rig.leftovers())
	for _, started := range rig.engines {
		require.True(t, started.stopped)
	}
}

func TestLiveOpenFailuresCleanUpTheWorkdir(t *testing.T) {
	tests := []openFailure{
		{name: "engine fails to start", startErr: errBoom, job: liveJob(scenario.SurfaceAPI, scenario.VariantSteady), wantErr: errBoom},
		{name: "unknown space fixture", job: liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Space: "absent"}), wantErr: os.ErrNotExist},
		{name: "no shell to drive", job: liveJob(scenario.SurfaceShell, scenario.VariantSteady), wantErr: variant.ErrSkipped},
		{name: "pairing has no route", noBindings: true, job: liveJob(scenario.SurfaceAPI, scenario.VariantSteady), wantErr: binding.ErrUnknownAction},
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
}

func (m *recordingMounter) Mount(
	_ context.Context,
	dir string,
) (
	func(context.Context) error,
	error,
) {
	if m.err != nil {
		return nil, m.err
	}
	m.mounted = append(m.mounted, dir)
	return m.release, nil
}

func (m *recordingMounter) release(
	context.Context,
) error {
	m.released++
	return nil
}

type mountCase struct {
	name    string
	variant scenario.Variant
	diskHit int
	slowHit int
}

func checkMounts(
	t *testing.T,
	tc mountCase,
) {
	t.Helper()
	rig := newLiveRig(t)
	disk, slow := &recordingMounter{}, &recordingMounter{}
	cfg := rig.config()
	cfg.DiskFull, cfg.SlowFS = disk, slow
	ctx := context.Background()
	session, err := variant.NewLive(cfg).Open(ctx, liveJob(scenario.SurfaceAPI, tc.variant))
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
	require.Len(t, disk.mounted, tc.diskHit)
	require.Len(t, slow.mounted, tc.slowHit)
	require.Equal(t, tc.diskHit, disk.released)
	require.Equal(t, tc.slowHit, slow.released)
	require.Empty(t, rig.leftovers())
}

func TestLiveMountsTheVolumeForItsVariantOnly(t *testing.T) {
	tests := []mountCase{
		{name: "steady mounts nothing", variant: scenario.VariantSteady},
		{name: "disk-full", variant: scenario.VariantDiskFull, diskHit: 1},
		{name: "slow-fs", variant: scenario.VariantSlowFS, slowHit: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkMounts(t, tc)
		})
	}
}

func TestLiveUnavailableVolumeSkipsTheCase(t *testing.T) {
	rig := newLiveRig(t)
	cfg := rig.config()
	cfg.DiskFull = &recordingMounter{err: errors.Join(variant.ErrSkipped, mount.ErrMountDenied)}
	_, err := variant.NewLive(cfg).Open(context.Background(), liveJob(scenario.SurfaceAPI, scenario.VariantDiskFull))
	require.ErrorIs(t, err, variant.ErrSkipped)
	require.Empty(t, rig.leftovers())
	require.Empty(t, rig.engines)
}

func noLauncher(
	context.Context,
	string,
	sandbox.Home,
) (
	variant.Shell,
	func(context.Context) error,
	error,
) {
	return variant.Shell{}, nil, errors.Join(variant.ErrSkipped, variant.ErrNoShell)
}

type shellRecorder struct {
	addresses []string
	stops     int
}

func (s *shellRecorder) launch(
	_ context.Context,
	address string,
	_ sandbox.Home,
) (
	variant.Shell,
	func(context.Context) error,
	error,
) {
	s.addresses = append(s.addresses, address)
	return variant.Shell{Restarter: newRig()}, s.stop, nil
}

func (s *shellRecorder) stop(
	context.Context,
) error {
	s.stops++
	return nil
}

type launchCase struct {
	name    string
	surface scenario.Surface
	launch  int
}

func checkLaunch(
	t *testing.T,
	tc launchCase,
) {
	t.Helper()
	rig := newLiveRig(t)
	recorder := &shellRecorder{}
	cfg := rig.config()
	cfg.Launch = recorder.launch
	ctx := context.Background()
	session, err := variant.NewLive(cfg).Open(ctx, liveJob(tc.surface, scenario.VariantSteady))
	require.NoError(t, err)
	require.Equal(t, tc.launch != 0, session.Shell.Restarter != nil)
	require.NoError(t, session.Close(ctx))
	require.Len(t, recorder.addresses, tc.launch)
	require.Equal(t, tc.launch, recorder.stops)
	require.Equal(t, tc.launch != 0, len(recorder.addresses) > 0 && recorder.addresses[0] == rig.address)
}

func TestLiveLaunchesTheShellOnShellSurfaces(t *testing.T) {
	tests := []launchCase{
		{name: "shell", surface: scenario.SurfaceShell, launch: 1},
		{name: "pane", surface: scenario.SurfacePane, launch: 1},
		{name: "api", surface: scenario.SurfaceAPI},
		{name: "cli", surface: scenario.SurfaceCLI},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkLaunch(t, tc)
		})
	}
}

func TestLiveRegistersTheGivenSpacesBeforeTheShellLaunches(t *testing.T) {
	rig := newLiveRig(t)
	var seenAtLaunch []string
	cfg := rig.config()
	cfg.Launch = func(
		context.Context,
		string,
		sandbox.Home,
	) (
		variant.Shell,
		func(context.Context) error,
		error,
	) {
		seenAtLaunch = rig.seen()
		return variant.Shell{Restarter: newRig()}, func(context.Context) error { return nil }, nil
	}
	given := scenario.Fixture{Space: "main"}
	_, err := variant.NewLive(cfg).Open(context.Background(), liveJob(scenario.SurfaceShell, scenario.VariantSteady, given))
	require.NoError(t, err)
	require.Contains(t, strings.Join(seenAtLaunch, " "), "space:main=")
}

func TestLiveCreatesTheGivenThreadsInTheFirstSpace(t *testing.T) {
	rig := newLiveRig(t)
	job := liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Space: "main"}, scenario.Fixture{Thread: "seed"})
	_, err := variant.NewLive(rig.config()).Open(context.Background(), job)
	require.NoError(t, err)
	require.Regexp(t, `thread:id-main:claude:[0-9a-f-]{36}`, strings.Join(rig.seen(), " "))
}

func TestLiveRefusesAThreadWithoutASpace(t *testing.T) {
	rig := newLiveRig(t)
	job := liveJob(scenario.SurfaceAPI, scenario.VariantSteady, scenario.Fixture{Thread: "seed"})
	_, err := variant.NewLive(rig.config()).Open(context.Background(), job)
	require.ErrorIs(t, err, variant.ErrThreadNeedsSpace)
}
