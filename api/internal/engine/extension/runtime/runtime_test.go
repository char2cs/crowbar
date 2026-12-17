package runtime_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

const (
	tinygoFixture  = "testdata/guests/build/tinygo.wasm"
	childModeEnv   = "CROWBAR_RUNTIME_CHECK_CHILD"
	mebibyte       = 1 << 20
	checkBudget    = 8 * mebibyte
	capInstance    = 4 * mebibyte
	cpuLimit       = 500 * time.Millisecond
	testSpace      = "space-1"
	denialScope    = "fs"
	pingResult     = "ping"
	componentMagic = "\x00asm\x0d\x00\x01\x00"
	indexSuffix    = ".index"

	instancesPerRound = 4
	loweredCalls      = 1000
	loweredHintBytes  = 24 << 10
)

func TestMain(m *testing.M) {
	if os.Getenv(childModeEnv) != "" {
		os.Exit(activateOverflowing())
	}
	os.Exit(m.Run())
}

var errUnexpectedResult = errors.New("action did not return an action result")

func sharedCache() (dir string) {
	return filepath.Join(os.TempDir(), "crowbar-runtime-checks")
}

func activateOverflowing() (code int) {
	ctx := context.Background()
	engine, err := runtime.New(ctx, benchConfig(sharedCache(), runtime.GlobalMemoryBudget))
	if err != nil {
		return 1
	}
	wasm, err := readFixture(benchFixture)
	if err != nil {
		return 1
	}
	module, err := engine.Compile(ctx, wasm)
	if err != nil {
		return 1
	}
	instance, err := engine.Instantiate(ctx, module, benchHost())
	if err != nil {
		return 1
	}
	params := []wacogo.Tuple2[string, string]{{F0: "mode", F1: "stack-overflow"}}
	if _, err = instance.Call(ctx, "activate", guestContext(params)); err != nil {
		return 3
	}
	return 0
}

func readFixture(path string) (
	data []byte,
	err error,
) {
	return os.ReadFile(filepath.FromSlash(path))
}

func mustRead(
	t *testing.T,
	path string,
) (
	data []byte,
) {
	t.Helper()
	data, err := readFixture(path)
	require.NoError(t, err)
	return data
}

func guestContext(
	params []wacogo.Tuple2[string, string],
) (
	value wacogo.Context,
) {
	return wacogo.Context{SpaceId: testSpace, Origin: wacogo.OriginUser{}, Params: params}
}

type fakeTimer struct {
	clock  *fakeClock
	fire   func()
	due    time.Time
	active bool
}

func (timer *fakeTimer) Stop() (wasActive bool) {
	return timer.clock.disarm(timer)
}

func (timer *fakeTimer) Reset(delay time.Duration) (wasActive bool) {
	return timer.clock.arm(timer, timer.clock.Now().Add(delay))
}

type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	cpu     time.Duration
	timers  []*fakeTimer
	created chan struct{}
}

func newFakeClock() (clock *fakeClock) {
	return &fakeClock{now: time.Unix(0, 0), created: make(chan struct{}, 16)}
}

func (clock *fakeClock) Now() (now time.Time) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	return clock.now
}

func (clock *fakeClock) AfterFunc(
	delay time.Duration,
	fire func(),
) (
	timer wacogo.BudgetTimer,
) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	made := &fakeTimer{clock: clock, fire: fire, due: clock.now.Add(delay), active: true}
	clock.timers = append(clock.timers, made)
	clock.created <- struct{}{}
	return made
}

func (clock *fakeClock) arm(
	timer *fakeTimer,
	due time.Time,
) (
	wasActive bool,
) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	wasActive = timer.active
	timer.due, timer.active = due, true
	return wasActive
}

func (clock *fakeClock) disarm(timer *fakeTimer) (wasActive bool) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	wasActive = timer.active
	timer.active = false
	return wasActive
}

func (clock *fakeClock) ThreadCPU() (
	cpu wacogo.ThreadCPU,
	err error,
) {
	return fakeThreadCPU{clock: clock}, nil
}

type fakeThreadCPU struct{ clock *fakeClock }

func (cpu fakeThreadCPU) Used() (
	used time.Duration,
	err error,
) {
	cpu.clock.mu.Lock()
	defer cpu.clock.mu.Unlock()
	return cpu.clock.cpu, nil
}

func (clock *fakeClock) Advance(by time.Duration) {
	clock.mu.Lock()
	clock.cpu += by
	clock.mu.Unlock()
	clock.AdvanceWall(by)
}

func (clock *fakeClock) AdvanceWall(by time.Duration) {
	clock.mu.Lock()
	clock.now = clock.now.Add(by)
	var due []*fakeTimer
	for _, timer := range clock.timers {
		if timer.active && !timer.due.After(clock.now) {
			timer.active = false
			due = append(due, timer)
		}
	}
	clock.mu.Unlock()
	for _, timer := range due {
		timer.fire()
	}
}

type checkChild struct {
	wacogo.ProcessChild
	chunks  []*wacogo.ProcessChunk
	reads   atomic.Int32
	drops   atomic.Int32
	blocked chan struct{}
	release chan struct{}
}

func (child *checkChild) Read(
	context.Context,
) (
	result wacogo.Result[*wacogo.ProcessChunk, wacogo.Error],
	err error,
) {
	index := int(child.reads.Add(1)) - 1
	if child.release != nil {
		child.blocked <- struct{}{}
		<-child.release
	}
	if index < len(child.chunks) {
		result.Ok = child.chunks[index]
	}
	return result, nil
}

func (child *checkChild) Drop(context.Context) (err error) {
	child.drops.Add(1)
	return nil
}

type checkProcess struct {
	child *checkChild
}

func (process checkProcess) Run(
	context.Context,
	wacogo.ProcessCommand,
) (
	result wacogo.Result[wacogo.ProcessChild, wacogo.Error],
	err error,
) {
	result.Ok = process.child
	return result, nil
}

type checkFolders struct {
	wacogo.Folders
	failure wacogo.Error
}

func (folders checkFolders) AllocatePath(
	_ context.Context,
	spaceID string,
	hint string,
) (
	result wacogo.Result[string, wacogo.Error],
	err error,
) {
	if folders.failure != nil {
		return wacogo.Result[string, wacogo.Error]{Err: folders.failure, Failed: true}, nil
	}
	result.Ok = spaceID + "/" + hint
	return result, nil
}

type checkFs struct {
	wacogo.Fs
	approved atomic.Bool
	reads    atomic.Int32
}

func (fs *checkFs) Read(
	context.Context,
	string,
	uint64,
	uint32,
) (
	result wacogo.Result[[]uint8, wacogo.Error],
	err error,
) {
	fs.reads.Add(1)
	if fs.approved.Load() {
		result.Ok = []uint8{1}
		return result, nil
	}
	denial := wacogo.ErrorDenied{Value: wacogo.DenialNeedsApproval{Value: denialScope}}
	return wacogo.Result[[]uint8, wacogo.Error]{Err: denial, Failed: true}, nil
}

type checkStorage struct {
	wacogo.Storage
	revision uint64
	reads    atomic.Int32
}

func (storage *checkStorage) Get(
	context.Context,
	string,
) (
	result wacogo.Result[*wacogo.StorageEntry, wacogo.Error],
	err error,
) {
	storage.reads.Add(1)
	result.Ok = &wacogo.StorageEntry{Value: []uint8("shared"), Revision: storage.revision}
	return result, nil
}

func newEngine(
	ctx context.Context,
	t *testing.T,
	config runtime.Config,
) (
	engine *runtime.Wacogo,
) {
	t.Helper()
	engine, err := runtime.New(ctx, config)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	return engine
}

func defaultEngine(
	ctx context.Context,
	t *testing.T,
) (
	engine *runtime.Wacogo,
) {
	t.Helper()
	return newEngine(ctx, t, benchConfig(sharedCache(), runtime.GlobalMemoryBudget))
}

func compileFixture(
	ctx context.Context,
	t *testing.T,
	engine *runtime.Wacogo,
	path string,
) (
	module runtime.Module,
) {
	t.Helper()
	module, err := engine.Compile(ctx, mustRead(t, path))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	return module
}

func spawn(
	ctx context.Context,
	t *testing.T,
	engine *runtime.Wacogo,
	module runtime.Module,
	host runtime.Host,
) (
	instance runtime.Instance,
) {
	t.Helper()
	instance, err := engine.Instantiate(ctx, module, host)
	require.NoError(t, err)
	t.Cleanup(func() { _ = instance.Close(ctx) })
	return instance
}

func act(
	ctx context.Context,
	instance runtime.Instance,
	id string,
	values string,
) (
	result wacogo.Result[wacogo.ActionResult, wacogo.Error],
	err error,
) {
	results, err := instance.Call(ctx, "action", id, guestContext(nil), values)
	if err != nil {
		return result, err
	}
	result, isAction := results[0].(wacogo.Result[wacogo.ActionResult, wacogo.Error])
	if !isAction {
		return result, errUnexpectedResult
	}
	return result, nil
}

func requirePing(
	ctx context.Context,
	t *testing.T,
	instance runtime.Instance,
) {
	t.Helper()
	result, err := act(ctx, instance, "ping", "")
	require.NoError(t, err)
	require.Equal(t, pingResult, result.Ok.Value)
}

func requirePings(
	ctx context.Context,
	t *testing.T,
	instance runtime.Instance,
	count int,
) {
	t.Helper()
	for range count {
		requirePing(ctx, t, instance)
	}
}

func requireCrash(
	t *testing.T,
	err error,
) {
	t.Helper()
	var crash *runtime.CrashError
	require.ErrorAs(t, err, &crash)
}

func blockedHost() (
	host runtime.Host,
	child *checkChild,
) {
	child = &checkChild{blocked: make(chan struct{}, 1), release: make(chan struct{})}
	host = benchHost()
	host.Process = checkProcess{child: child}
	return host, child
}

func startBlocked(
	ctx context.Context,
	instance runtime.Instance,
	child *checkChild,
) (
	finished chan error,
) {
	finished = make(chan error, 1)
	go func() {
		_, err := act(ctx, instance, "block-read", "")
		finished <- err
	}()
	<-child.blocked
	return finished
}

type guestFixture struct {
	name string
	path string
}

func guestFixtures() (fixtures []guestFixture) {
	return []guestFixture{
		{name: "rust", path: benchFixture},
		{name: "tinygo", path: tinygoFixture},
	}
}

type allocationCase struct {
	name    string
	path    string
	failure wacogo.Error
	want    string
}

func allocationCases() (cases []allocationCase) {
	for _, fixture := range guestFixtures() {
		cases = append(cases,
			allocationCase{name: fixture.name + " value round trips", path: fixture.path, want: testSpace + "/docs"},
			allocationCase{
				name:    fixture.name + " invalid variant",
				path:    fixture.path,
				failure: wacogo.ErrorInvalid{Value: "bad hint"},
			},
			allocationCase{
				name:    fixture.name + " unavailable variant",
				path:    fixture.path,
				failure: wacogo.ErrorUnavailable{Value: "folders"},
			},
		)
	}
	return cases
}

func TestCheck1ImportsCarryValuesBothWays(t *testing.T) {
	for _, tc := range allocationCases() {
		t.Run(tc.name, func(t *testing.T) {
			requireAllocation(t, tc.path, tc.failure, tc.want)
		})
	}
}

func requireAllocation(
	t *testing.T,
	path string,
	failure wacogo.Error,
	want string,
) {
	t.Helper()
	ctx := context.Background()
	engine := defaultEngine(ctx, t)
	host := benchHost()
	host.Folders = checkFolders{failure: failure}
	instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, path), host)
	result, err := act(ctx, instance, "allocate", "docs")
	require.NoError(t, err)
	require.Equal(t, failure != nil, result.Failed)
	require.Equal(t, failure, result.Err)
	require.Equal(t, want, strings.Trim(result.Ok.Value, `"`))
}

func TestGuestsKeepLoweredArgumentsAcrossCollections(t *testing.T) {
	for _, fixture := range guestFixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			ctx := context.Background()
			engine := defaultEngine(ctx, t)
			host := benchHost()
			host.Folders = checkFolders{}
			instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, fixture.path), host)
			requireAllocatedRepeatedly(ctx, t, instance)
		})
	}
}

func requireAllocatedRepeatedly(
	ctx context.Context,
	t *testing.T,
	instance runtime.Instance,
) {
	t.Helper()
	hint := strings.Repeat("h", loweredHintBytes)
	for call := range loweredCalls {
		requireAllocated(ctx, t, instance, hint, call)
	}
}

func requireAllocated(
	ctx context.Context,
	t *testing.T,
	instance runtime.Instance,
	hint string,
	call int,
) {
	t.Helper()
	result, err := act(ctx, instance, "allocate", hint)
	require.NoError(t, err, "call %d", call)
	require.False(t, result.Failed, "call %d", call)
	require.Equal(t, testSpace+"/"+hint, strings.Trim(result.Ok.Value, `"`), "call %d", call)
}

func TestCheck2ResourceHandlesAreReadAndDropped(t *testing.T) {
	stdout := wacogo.ProcessChunk(wacogo.ProcessChunkStdout{Value: []uint8("out")})
	cases := []struct {
		name   string
		chunks []*wacogo.ProcessChunk
		reads  int32
	}{
		{name: "drained at once", reads: 1},
		{name: "read in a loop", chunks: []*wacogo.ProcessChunk{&stdout, &stdout}, reads: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			engine := defaultEngine(ctx, t)
			child := &checkChild{chunks: tc.chunks}
			host := benchHost()
			host.Process = checkProcess{child: child}
			instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), host)
			result, err := act(ctx, instance, "block-read", "")
			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tc.reads, child.reads.Load())
			require.Equal(t, int32(1), child.drops.Load())
		})
	}
}

func TestCheck3BlockedImportLeavesOthersRunning(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{name: "same extension", path: benchFixture},
		{name: "another extension", path: tinygoFixture},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			engine := defaultEngine(ctx, t)
			stuckHost, child := blockedHost()
			stuck := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), stuckHost)
			finished := startBlocked(ctx, stuck, child)
			other := spawn(ctx, t, engine, compileFixture(ctx, t, engine, tc.path), benchHost())
			requirePings(ctx, t, other, 50)
			close(child.release)
			require.NoError(t, <-finished)
		})
	}
}

func cpuConfig(
	dir string,
	clock wacogo.BudgetClock,
) (
	config runtime.Config,
) {
	config = benchConfig(dir, runtime.GlobalMemoryBudget)
	config.Clock = clock
	config.Limits = runtime.Limits{CPU: cpuLimit}
	return config
}

func TestCheck4CPUBudgetStopsRunawayGuest(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	engine := newEngine(ctx, t, cpuConfig(sharedCache(), clock))
	module := compileFixture(ctx, t, engine, benchFixture)
	spinner := spawn(ctx, t, engine, module, benchHost())
	go func() {
		<-clock.created
		clock.Advance(cpuLimit)
	}()
	_, err := act(ctx, spinner, "spin", "")
	require.ErrorIs(t, err, runtime.ErrCPUBudget)
	_, err = act(ctx, spinner, "ping", "")
	require.Error(t, err)
	requirePing(ctx, t, spawn(ctx, t, engine, module, benchHost()))
}

func TestCheck4TimeBlockedInImportIsNotCharged(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	engine := newEngine(ctx, t, cpuConfig(sharedCache(), clock))
	host, child := blockedHost()
	instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), host)
	finished := startBlocked(ctx, instance, child)
	clock.Advance(10 * cpuLimit)
	close(child.release)
	require.NoError(t, <-finished)
}

func TestCheck4WallTimeWithoutCPUDoesNotTrap(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	engine := newEngine(ctx, t, cpuConfig(sharedCache(), clock))
	host, child := blockedHost()
	instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), host)
	finished := startBlocked(ctx, instance, child)
	clock.AdvanceWall(10 * cpuLimit)
	close(child.release)
	require.NoError(t, <-finished)
}

func TestCheck5LinearMemoryCapTrapsGrowth(t *testing.T) {
	ctx := context.Background()
	config := benchConfig(sharedCache(), runtime.GlobalMemoryBudget)
	config.InstanceMemory = capInstance
	engine := newEngine(ctx, t, config)
	module := compileFixture(ctx, t, engine, benchFixture)
	_, err := act(ctx, spawn(ctx, t, engine, module, benchHost()), "grow", "")
	requireCrash(t, err)
	requirePing(ctx, t, spawn(ctx, t, engine, module, benchHost()))
}

func TestCheck6ImportOutsideAllowedSetIsRejected(t *testing.T) {
	cases := []struct {
		name  string
		iface string
	}{
		{name: "sockets", iface: "wasi:sockets/tcp@0.2.0"},
		{name: "http", iface: "wasi:http/types@0.2.0"},
		{name: "unknown interface", iface: "acme:thing/widget@1.0.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			_, err := defaultEngine(ctx, t).Compile(ctx, componentImporting(tc.iface))
			var rejected *runtime.ImportCheckError
			require.ErrorAs(t, err, &rejected)
			require.Equal(t, tc.iface, rejected.Name)
			require.ErrorIs(t, err, runtime.ErrImportNotAllowed)
		})
	}
}

func componentImporting(iface string) (wasm []byte) {
	imports := append([]byte{0x01, 0x00, byte(len(iface))}, iface...)
	imports = append(imports, 0x05, 0x00)
	wasm = append([]byte(componentMagic), 0x07, 0x03, 0x01, 0x42, 0x00)
	wasm = append(wasm, 0x0a, byte(len(imports)))
	return append(wasm, imports...)
}

func cacheEntry(
	t *testing.T,
	dir string,
	wasm []byte,
) (
	path string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		info, infoErr := entry.Info()
		require.NoError(t, infoErr)
		isEntry := info.Mode().IsRegular() && !strings.HasSuffix(entry.Name(), indexSuffix)
		if isEntry && info.Size() == int64(len(wasm)) {
			return filepath.Join(dir, entry.Name())
		}
	}
	require.FailNow(t, "no cache entry for the compiled component")
	return ""
}

func seedCache(
	ctx context.Context,
	t *testing.T,
	dir string,
	wasm []byte,
) (
	entry string,
) {
	t.Helper()
	module, err := newEngine(ctx, t, benchConfig(dir, runtime.GlobalMemoryBudget)).Compile(ctx, wasm)
	require.NoError(t, err)
	require.NoError(t, module.Close(ctx))
	return cacheEntry(t, dir, wasm)
}

func TestCheck7CompileCacheServesWarmLoads(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	wasm := mustRead(t, benchFixture)
	entry := seedCache(ctx, t, dir, wasm)
	before, err := os.Stat(entry)
	require.NoError(t, err)
	module, err := newEngine(ctx, t, benchConfig(dir, runtime.GlobalMemoryBudget)).Compile(ctx, wasm)
	require.NoError(t, err)
	require.NoError(t, module.Close(ctx))
	after, err := os.Stat(entry)
	require.NoError(t, err)
	require.True(t, os.SameFile(before, after))
}

func TestCacheEntriesCountsCompiledModules(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(ctx, t, benchConfig(t.TempDir(), runtime.GlobalMemoryBudget))
	before, err := engine.CacheEntries()
	require.NoError(t, err)

	module := compileFixture(ctx, t, engine, benchFixture)
	require.NoError(t, module.Close(ctx))
	after, err := engine.CacheEntries()

	require.NoError(t, err)
	require.Equal(t, 0, before)
	require.Equal(t, 1, after)
}

func TestCheck8InstancesShareStorage(t *testing.T) {
	ctx := context.Background()
	engine := defaultEngine(ctx, t)
	module := compileFixture(ctx, t, engine, benchFixture)
	storage := &checkStorage{revision: 7}
	stuckHost, child := blockedHost()
	stuckHost.Storage = storage
	finished := startBlocked(ctx, spawn(ctx, t, engine, module, stuckHost), child)
	for range 2 {
		host := benchHost()
		host.Storage = storage
		_, err := act(ctx, spawn(ctx, t, engine, module, host), "panic-import", "")
		require.NoError(t, err)
	}
	require.Equal(t, int32(2), storage.reads.Load())
	close(child.release)
	require.NoError(t, <-finished)
}

func TestInstancesOfOneModuleInstantiateConcurrentlyAndInSequence(t *testing.T) {
	for _, fixture := range guestFixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			ctx := context.Background()
			engine := defaultEngine(ctx, t)
			module := compileFixture(ctx, t, engine, fixture.path)
			failures := instantiateConcurrently(ctx, engine, module)
			requireInstantiatesTwice(ctx, t, engine, module)
			requireNoFailures(t, failures)
		})
	}
}

func requireInstantiatesTwice(
	ctx context.Context,
	t *testing.T,
	engine *runtime.Wacogo,
	module runtime.Module,
) {
	t.Helper()
	for range 2 {
		instance, err := engine.Instantiate(ctx, module, benchHost())
		require.NoError(t, err)
		require.NoError(t, instance.Close(ctx))
	}
}

func requireNoFailures(
	t *testing.T,
	failures chan error,
) {
	t.Helper()
	for err := range failures {
		require.NoError(t, err)
	}
}

func instantiateConcurrently(
	ctx context.Context,
	engine *runtime.Wacogo,
	module runtime.Module,
) (
	failures chan error,
) {
	var group sync.WaitGroup
	failures = make(chan error, instancesPerRound)
	for range instancesPerRound {
		group.Go(func() { failures <- instantiateAndClose(ctx, engine, module) })
	}
	group.Wait()
	close(failures)
	return failures
}

func instantiateAndClose(
	ctx context.Context,
	engine *runtime.Wacogo,
	module runtime.Module,
) (
	err error,
) {
	instance, err := engine.Instantiate(ctx, module, benchHost())
	if err != nil {
		return err
	}
	return instance.Close(ctx)
}

func TestCheck10PanicInImportIsContained(t *testing.T) {
	ctx := context.Background()
	engine := defaultEngine(ctx, t)
	host := benchHost()
	host.Storage = struct{ wacogo.Storage }{}
	crashing := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), host)
	_, err := act(ctx, crashing, "panic-import", "")
	requireCrash(t, err)
	requirePing(ctx, t, spawn(ctx, t, engine, compileFixture(ctx, t, engine, tinygoFixture), benchHost()))
}

func TestCheck11CorruptCacheEntriesAreRecompiled(t *testing.T) {
	cases := []struct {
		name    string
		corrupt func([]byte) []byte
		version string
	}{
		{name: "truncated", corrupt: truncate, version: benchVersion},
		{name: "bit flipped", corrupt: flipBit, version: benchVersion},
		{name: "wrong runtime version", corrupt: unchanged, version: "newer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			wasm := mustRead(t, benchFixture)
			entry := seedCache(ctx, t, dir, wasm)
			require.NoError(t, os.WriteFile(entry, tc.corrupt(append([]byte(nil), wasm...)), 0o600))
			config := benchConfig(dir, runtime.GlobalMemoryBudget)
			config.Version = tc.version
			module, err := newEngine(ctx, t, config).Compile(ctx, wasm)
			require.NoError(t, err)
			require.NoError(t, module.Close(ctx))
			require.Equal(t, wasm, mustRead(t, entry))
		})
	}
}

func truncate(data []byte) (cut []byte) {
	return data[:len(data)/2]
}

func flipBit(data []byte) (flipped []byte) {
	data[len(data)/2] ^= 0x01
	return data
}

func unchanged(data []byte) (same []byte) {
	return data
}

func TestCheck12GlobalMemoryBudgetAdmitsFourInstances(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(ctx, t, benchConfig(sharedCache(), checkBudget))
	module := compileFixture(ctx, t, engine, benchFixture)
	var admitted []runtime.Instance
	for range 4 {
		admitted = append(admitted, spawn(ctx, t, engine, module, benchHost()))
	}
	_, err := engine.Instantiate(ctx, module, benchHost())
	require.ErrorIs(t, err, runtime.ErrMemoryUnavailable)
	_, err = act(ctx, admitted[0], "grow", "")
	requireCrash(t, err)
	require.NoError(t, admitted[1].Close(ctx))
	replacement, err := engine.Instantiate(ctx, module, benchHost())
	require.NoError(t, err)
	require.NoError(t, replacement.Close(ctx))
}

func TestCheck13StackOverflowOnActivationFailsTheStart(t *testing.T) {
	command := exec.CommandContext(context.Background(), os.Args[0])
	command.Env = append(os.Environ(), childModeEnv+"=1")
	err := command.Run()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.NotZero(t, exit.ExitCode())
}

func TestPermissionRoundTrip(t *testing.T) {
	for _, fixture := range guestFixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			ctx := context.Background()
			engine := defaultEngine(ctx, t)
			fs := &checkFs{}
			host := benchHost()
			host.Fs = fs
			instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, fixture.path), host)
			denied, err := act(ctx, instance, "denied", "")
			require.NoError(t, err)
			want := wacogo.ErrorDenied{Value: wacogo.DenialNeedsApproval{Value: denialScope}}
			require.True(t, denied.Failed)
			require.Equal(t, want, denied.Err)
			require.Equal(t, int32(1), fs.reads.Load())
			fs.approved.Store(true)
			retried, err := act(ctx, instance, "denied", "")
			require.NoError(t, err)
			require.False(t, retried.Failed)
			require.Equal(t, int32(2), fs.reads.Load())
		})
	}
}
