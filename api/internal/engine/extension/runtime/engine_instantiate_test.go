package runtime_test

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestCheck1ImportsCarryValuesBothWays(t *testing.T) {
	for _, tc := range allocationCases() {
		t.Run(tc.name, func(t *testing.T) {
			requireAllocation(t, tc.path, tc.failure, tc.want)
		})
	}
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

func TestCheck2ResourceHandlesAreReadAndDropped(t *testing.T) {
	stdout := witprocess.Chunk(witprocess.ChunkStdout{Value: []uint8("out")})
	cases := []struct {
		name   string
		chunks []*witprocess.Chunk
		reads  int32
	}{
		{name: "drained at once", reads: 1},
		{name: "read in a loop", chunks: []*witprocess.Chunk{&stdout, &stdout}, reads: 3},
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

func TestCheck5LinearMemoryCapTrapsGrowth(t *testing.T) {
	ctx := context.Background()
	config := benchConfig(sharedCache(), memory.GlobalLimit)
	config.InstanceMemory = capInstance
	engine := newEngine(ctx, t, config)
	module := compileFixture(ctx, t, engine, benchFixture)
	_, err := act(ctx, spawn(ctx, t, engine, module, benchHost()), "grow", "")
	requireCrash(t, err)
	requirePing(ctx, t, spawn(ctx, t, engine, module, benchHost()))
}

func TestDeclaredMemoryLimitAppliesToTheInstance(t *testing.T) {
	cases := []struct {
		name    string
		memory  uint64
		atLeast uint64
		atMost  uint64
	}{
		{name: "no declaration keeps the default", atMost: 64 * mebibyte},
		{name: "declared 128 MiB admits an 80 MiB grow", memory: 128 * mebibyte, atLeast: 80 * mebibyte, atMost: 128 * mebibyte},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireGrowthWithin(t, tc.memory, tc.atLeast, tc.atMost)
		})
	}
}

func requireGrowthWithin(
	t *testing.T,
	declared uint64,
	atLeast uint64,
	atMost uint64,
) {
	t.Helper()
	ctx := context.Background()
	engine := defaultEngine(ctx, t)
	module := compileFixture(ctx, t, engine, benchFixture)
	instance, err := engine.Instantiate(ctx, module, benchHost(), guest.Limits{Memory: declared})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, instance.Close(ctx)) })

	_, err = act(ctx, instance, "grow", "")

	requireCrash(t, err)
	require.GreaterOrEqual(t, instance.Usage().Memory, atLeast)
	require.LessOrEqual(t, instance.Usage().Memory, atMost)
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

func TestCheck10PanicInImportIsContained(t *testing.T) {
	ctx := context.Background()
	engine := defaultEngine(ctx, t)
	host := benchHost()
	host.Storage = struct{ witstorage.Host }{}
	crashing := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), host)
	_, err := act(ctx, crashing, "panic-import", "")
	requireCrash(t, err)
	requirePing(ctx, t, spawn(ctx, t, engine, compileFixture(ctx, t, engine, tinygoFixture), benchHost()))
}

func TestCheck13StackOverflowOnActivationFailsTheStart(t *testing.T) {
	command := exec.CommandContext(context.Background(), os.Args[0])
	command.Env = append(os.Environ(), childModeEnv+"=1")
	err := command.Run()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.NotZero(t, exit.ExitCode())
}

func TestWacogoInstantiateRefusesWhenBudgetFull(t *testing.T) {
	ctx := context.Background()
	engine, err := runtime.New(ctx, benchConfig(t.TempDir(), 0))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	module, err := engine.Compile(ctx, benchWasm(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	_, err = engine.Instantiate(ctx, module, benchHost(), guest.Limits{})
	require.ErrorIs(t, err, memory.ErrUnavailable)
}

type checkChild struct {
	witprocess.Child
	chunks  []*witprocess.Chunk
	reads   atomic.Int32
	drops   atomic.Int32
	blocked chan struct{}
	release chan struct{}
}

func (child *checkChild) Read(
	context.Context,
) (
	result witabi.Result[*witprocess.Chunk, wittypes.Error],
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
	witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	result.Ok = process.child
	return result, nil
}

type checkFolders struct {
	witfolders.Host
	failure wittypes.Error
}

func (folders checkFolders) AllocatePath(
	_ context.Context,
	spaceID string,
	hint string,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	if folders.failure != nil {
		return witabi.Result[string, wittypes.Error]{Err: folders.failure, Failed: true}, nil
	}
	result.Ok = spaceID + "/" + hint
	return result, nil
}

type checkFs struct {
	witfs.Host
	approved atomic.Bool
	reads    atomic.Int32
}

func (fs *checkFs) Read(
	context.Context,
	string,
	uint64,
	uint32,
) (
	result witabi.Result[[]uint8, wittypes.Error],
	err error,
) {
	fs.reads.Add(1)
	if fs.approved.Load() {
		result.Ok = []uint8{1}
		return result, nil
	}
	denial := wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: denialScope}}
	return witabi.Result[[]uint8, wittypes.Error]{Err: denial, Failed: true}, nil
}

type checkStorage struct {
	witstorage.Host
	revision uint64
	reads    atomic.Int32
}

func (storage *checkStorage) Get(
	context.Context,
	string,
) (
	result witabi.Result[*witstorage.Entry, wittypes.Error],
	err error,
) {
	storage.reads.Add(1)
	result.Ok = &witstorage.Entry{Value: []uint8("shared"), Revision: storage.revision}
	return result, nil
}

func blockedHost() (
	host wit.Imports,
	child *checkChild,
) {
	child = &checkChild{blocked: make(chan struct{}, 1), release: make(chan struct{})}
	host = benchHost()
	host.Process = checkProcess{child: child}
	return host, child
}

func startBlocked(
	ctx context.Context,
	instance guest.Instance,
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
	failure wittypes.Error
	want    string
}

func allocationCases() (cases []allocationCase) {
	for _, fixture := range guestFixtures() {
		cases = append(cases,
			allocationCase{name: fixture.name + " value round trips", path: fixture.path, want: testSpace + "/docs"},
			allocationCase{
				name:    fixture.name + " invalid variant",
				path:    fixture.path,
				failure: wittypes.ErrorInvalid{Value: "bad hint"},
			},
			allocationCase{
				name:    fixture.name + " unavailable variant",
				path:    fixture.path,
				failure: wittypes.ErrorUnavailable{Value: "folders"},
			},
		)
	}
	return cases
}

func requireAllocation(
	t *testing.T,
	path string,
	failure wittypes.Error,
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

func requireAllocatedRepeatedly(
	ctx context.Context,
	t *testing.T,
	instance guest.Instance,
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
	instance guest.Instance,
	hint string,
	call int,
) {
	t.Helper()
	result, err := act(ctx, instance, "allocate", hint)
	require.NoError(t, err, "call %d", call)
	require.False(t, result.Failed, "call %d", call)
	require.Equal(t, testSpace+"/"+hint, strings.Trim(result.Ok.Value, `"`), "call %d", call)
}

func requireInstantiatesTwice(
	ctx context.Context,
	t *testing.T,
	engine *runtime.Engine,
	module loader.Module,
) {
	t.Helper()
	for range 2 {
		instance, err := engine.Instantiate(ctx, module, benchHost(), guest.Limits{})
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
	engine *runtime.Engine,
	module loader.Module,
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
	engine *runtime.Engine,
	module loader.Module,
) (
	err error,
) {
	instance, err := engine.Instantiate(ctx, module, benchHost(), guest.Limits{})
	if err != nil {
		return err
	}
	return instance.Close(ctx)
}
