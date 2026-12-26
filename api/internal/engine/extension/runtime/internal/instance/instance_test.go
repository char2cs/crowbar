package instance

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witcalls "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/calls"
	witconstraints "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/constraints"
	witdecorations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/decorations"
	witevents "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/events"
	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	witinterop "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/interop"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	witmigration "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/migration"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	witsecret "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/secret"
	witsettings "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/settings"
	witspaces "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/spaces"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	witthreads "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/threads"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/wasmtools"
	"github.com/stretchr/testify/require"
)

const importerSource = `(component (import %q (instance (export "probe" (func)))))`

func parseImporter(
	ctx context.Context,
	t *testing.T,
	importName string,
) (
	wasm []byte,
) {
	t.Helper()
	tool, err := wasmtools.Default(ctx)
	require.NoError(t, err)
	wasm, err = tool.Parse(ctx, fmt.Appendf(nil, importerSource, importName))
	require.NoError(t, err)
	return wasm
}

func TestNewReportsComponentsWithoutTheGuestExport(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module, err := linker.Compile(ctx, parseImporter(ctx, t, "wasi:io/poll@0.2.0"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	built, err := New(ctx, linker, module, wit.Imports{}, testAccount(t))
	require.Nil(t, built)
	require.Error(t, err)
}

func TestInstanceSharesBindingsAndClosesIdempotently(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	imports := withHostBasics(wit.Imports{})
	first, err := New(ctx, linker, module, imports, testAccount(t))
	require.NoError(t, err)
	second, err := New(ctx, linker, module, imports, testAccount(t))
	require.NoError(t, err)
	require.NoError(t, first.Close(ctx))
	require.NoError(t, first.Close(ctx))
	results, err := second.Call(ctx, "action", "still-works", testContext(), "")
	require.NoError(t, err)
	require.Equal(t, "still-works", actionOutcome(t, results).Ok.Value)
	require.NoError(t, second.Close(ctx))
}

const (
	fixtureDir    = "../../testdata/guests/build"
	rustFixture   = "rust.wasm"
	tinygoFixture = "tinygo.wasm"
	testSpaceID   = "space-1"
)

func fixtureNames() (names []string) {
	return []string{rustFixture, tinygoFixture}
}

type foldersFake struct {
	witfolders.Host
	mu        sync.Mutex
	allocated [][2]string
}

func (fake *foldersFake) AllocatePath(
	_ context.Context,
	spaceID string,
	hint string,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.allocated = append(fake.allocated, [2]string{spaceID, hint})
	return witabi.Result[string, wittypes.Error]{Ok: "/allocated/" + hint}, nil
}

type fsFake struct {
	witfs.Host
	denial wittypes.Denial
}

func (fake fsFake) Read(
	context.Context,
	string,
	uint64,
	uint32,
) (
	result witabi.Result[[]uint8, wittypes.Error],
	err error,
) {
	return witabi.Result[[]uint8, wittypes.Error]{Failed: true, Err: wittypes.ErrorDenied{Value: fake.denial}}, nil
}

type storageFake struct {
	witstorage.Host
}

func (storageFake) Get(
	context.Context,
	string,
) (
	result witabi.Result[*witstorage.Entry, wittypes.Error],
	err error,
) {
	values := make([]bool, 0)
	position := len(values) + 1
	_ = values[position]
	return witabi.Result[*witstorage.Entry, wittypes.Error]{}, nil
}

type childFake struct {
	chunks  int
	reads   int
	drops   int
	kills   int
	entered chan struct{}
	release chan struct{}
}

func (child *childFake) Read(
	context.Context,
) (
	result witabi.Result[*witprocess.Chunk, wittypes.Error],
	err error,
) {
	if child.entered != nil {
		child.entered <- struct{}{}
		<-child.release
	}
	if child.reads == child.chunks {
		return witabi.Result[*witprocess.Chunk, wittypes.Error]{}, nil
	}
	child.reads++
	var chunk witprocess.Chunk = witprocess.ChunkStdout{Value: []uint8{1}}
	return witabi.Result[*witprocess.Chunk, wittypes.Error]{Ok: &chunk}, nil
}

func (child *childFake) Wait(
	context.Context,
) (
	result witabi.Result[int32, wittypes.Error],
	err error,
) {
	return witabi.Result[int32, wittypes.Error]{}, nil
}

func (child *childFake) Kill(context.Context) (err error) {
	child.kills++
	return nil
}

func (child *childFake) Drop(context.Context) (err error) {
	child.drops++
	return nil
}

type processFake struct {
	child *childFake
}

func (fake processFake) Run(
	context.Context,
	witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	return witabi.Result[witprocess.Child, wittypes.Error]{Ok: fake.child}, nil
}

type clockFake struct{}

func (clockFake) Now(
	context.Context,
) (
	datetime witwallclock.Datetime,
	err error,
) {
	return witwallclock.Datetime{}, nil
}

func (clockFake) Resolution(
	context.Context,
) (
	datetime witwallclock.Datetime,
	err error,
) {
	return witwallclock.Datetime{}, nil
}

type randomFake struct{}

func (randomFake) GetRandomBytes(
	_ context.Context,
	length uint64,
) (
	data []uint8,
	err error,
) {
	return make([]uint8, length), nil
}

func (randomFake) GetRandomU64(
	context.Context,
) (
	value uint64,
	err error,
) {
	return 0, nil
}

func withHostBasics(imports wit.Imports) wit.Imports {
	imports.WallClock = clockFake{}
	imports.Random = randomFake{}
	if imports.Calls == nil {
		imports.Calls = struct{ witcalls.Host }{}
	}
	if imports.Constraints == nil {
		imports.Constraints = struct{ witconstraints.Host }{}
	}
	if imports.Decorations == nil {
		imports.Decorations = struct{ witdecorations.Host }{}
	}
	if imports.Events == nil {
		imports.Events = struct{ witevents.Host }{}
	}
	if imports.Folders == nil {
		imports.Folders = struct{ witfolders.Host }{}
	}
	if imports.Fs == nil {
		imports.Fs = struct{ witfs.Host }{}
	}
	if imports.Interop == nil {
		imports.Interop = struct{ witinterop.Host }{}
	}
	if imports.Log == nil {
		imports.Log = struct{ witlog.Host }{}
	}
	if imports.Migration == nil {
		imports.Migration = struct{ witmigration.Host }{}
	}
	if imports.Net == nil {
		imports.Net = struct{ witnet.Host }{}
	}
	if imports.Operations == nil {
		imports.Operations = struct{ witoperations.Host }{}
	}
	if imports.Process == nil {
		imports.Process = struct{ witprocess.Host }{}
	}
	if imports.Secret == nil {
		imports.Secret = struct{ witsecret.Host }{}
	}
	if imports.Settings == nil {
		imports.Settings = struct{ witsettings.Host }{}
	}
	if imports.Spaces == nil {
		imports.Spaces = struct{ witspaces.Host }{}
	}
	if imports.Storage == nil {
		imports.Storage = struct{ witstorage.Host }{}
	}
	if imports.Threads == nil {
		imports.Threads = struct{ witthreads.Host }{}
	}
	return imports
}

func fixtureBytes(
	tb testing.TB,
	name string,
) (
	wasm []byte,
) {
	tb.Helper()
	wasm, err := os.ReadFile(filepath.Join(fixtureDir, name))
	require.NoError(tb, err, "build the guest fixtures with make -C ../../testdata/guests")
	return wasm
}

type testLoader struct {
	loader.Linker
	compile func(ctx context.Context, wasm []byte) (loader.Module, error)
}

func (linker *testLoader) Compile(
	ctx context.Context,
	wasm []byte,
) (
	module loader.Module,
	err error,
) {
	return linker.compile(ctx, wasm)
}

func newTestLoader(
	ctx context.Context,
	tb testing.TB,
) (
	linker *testLoader,
) {
	tb.Helper()
	engine := wacogo.NewEngine(ctx)
	tb.Cleanup(func() { require.NoError(tb, engine.Close(ctx)) })
	bound, compile, err := loader.New(ctx, engine, io.Discard)
	require.NoError(tb, err)
	linker = &testLoader{Linker: bound, compile: compile}
	tb.Cleanup(func() { require.NoError(tb, linker.Close(ctx)) })
	return linker
}

func compileFixture(
	ctx context.Context,
	tb testing.TB,
	linker *testLoader,
	name string,
) (
	module loader.Module,
) {
	tb.Helper()
	module, err := linker.Compile(ctx, fixtureBytes(tb, name))
	require.NoError(tb, err)
	tb.Cleanup(func() { require.NoError(tb, module.Close(ctx)) })
	return module
}

func instantiateFixture(
	ctx context.Context,
	tb testing.TB,
	linker *testLoader,
	module loader.Module,
	imports wit.Imports,
) (
	instance *running,
) {
	tb.Helper()
	built, err := New(ctx, linker, module, withHostBasics(imports), testAccount(tb))
	require.NoError(tb, err)
	instance, ok := built.(*running)
	require.True(tb, ok)
	tb.Cleanup(func() { require.NoError(tb, instance.Close(ctx)) })
	return instance
}

func testAccount(
	tb testing.TB,
) (
	account memory.Account,
) {
	tb.Helper()
	account, err := memory.NewBudget(memory.GlobalLimit).Admit(memory.DefaultInstanceLimit)
	require.NoError(tb, err)
	tb.Cleanup(account.Close)
	return account
}

func testContext() wittypes.Context {
	return wittypes.Context{
		HostId:     "local",
		SpaceId:    testSpaceID,
		SpaceRoot:  "/space",
		Origin:     wittypes.OriginAgent{Value: "claude"},
		DeadlineMs: 1000,
		TraceId:    "trace-1",
		Params:     []witabi.Tuple2[string, string]{{F0: "k", F1: "v"}},
	}
}

func actionOutcome(
	tb testing.TB,
	results []any,
) (
	outcome witabi.Result[wittypes.ActionResult, wittypes.Error],
) {
	tb.Helper()
	require.Len(tb, results, 1)
	outcome, ok := results[0].(witabi.Result[wittypes.ActionResult, wittypes.Error])
	require.True(tb, ok, "result is %T", results[0])
	return outcome
}

type actionCase struct {
	name       string
	id         string
	values     string
	wantValue  string
	wantDenial wittypes.Denial
}

func verifyAction(
	t *testing.T,
	fixture string,
	tt actionCase,
) {
	t.Helper()
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, fixture)
	folders := &foldersFake{}
	denial := wittypes.DenialNeedsApproval{Value: "fs:read-write"}
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{
		Folders: folders,
		Fs:      fsFake{denial: denial},
	})
	results, err := instance.Call(ctx, "action", tt.id, testContext(), tt.values)
	require.NoError(t, err)
	outcome := actionOutcome(t, results)
	if tt.wantDenial != nil {
		require.True(t, outcome.Failed)
		require.Equal(t, wittypes.ErrorDenied{Value: tt.wantDenial}, outcome.Err)
		return
	}
	require.False(t, outcome.Failed)
	require.Equal(t, tt.wantValue, outcome.Ok.Value)
	if tt.id == "allocate" {
		require.Equal(t, [][2]string{{testSpaceID, tt.values}}, folders.allocated)
	}
}

type operationFake struct {
	witoperations.Operation
	drops int
}

func (operation *operationFake) Drop(context.Context) (err error) {
	operation.drops++
	return nil
}

type operationsFake struct {
	witoperations.Host
	operation *operationFake
}

func (fake operationsFake) Start(
	context.Context,
	string,
	string,
	*string,
	*string,
) (
	result witabi.Result[witoperations.Operation, wittypes.Error],
	err error,
) {
	return witabi.Result[witoperations.Operation, wittypes.Error]{Ok: fake.operation}, nil
}
