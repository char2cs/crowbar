package instance

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/require"
)

const (
	fixtureDir    = "../testdata/guests/build"
	rustFixture   = "rust.wasm"
	tinygoFixture = "tinygo.wasm"
	testSpaceID   = "space-1"
)

func fixtureNames() (names []string) {
	return []string{rustFixture, tinygoFixture}
}

type foldersFake struct {
	wit.Folders
	mu        sync.Mutex
	allocated [][2]string
}

func (fake *foldersFake) AllocatePath(
	_ context.Context,
	spaceID string,
	hint string,
) (
	result wit.Result[string, wit.Error],
	err error,
) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.allocated = append(fake.allocated, [2]string{spaceID, hint})
	return wit.Result[string, wit.Error]{Ok: "/allocated/" + hint}, nil
}

type fsFake struct {
	wit.Fs
	denial wit.Denial
}

func (fake fsFake) Read(
	context.Context,
	string,
	uint64,
	uint32,
) (
	result wit.Result[[]uint8, wit.Error],
	err error,
) {
	return wit.Result[[]uint8, wit.Error]{Failed: true, Err: wit.ErrorDenied{Value: fake.denial}}, nil
}

type storageFake struct {
	wit.Storage
}

func (storageFake) Get(
	context.Context,
	string,
) (
	result wit.Result[*wit.StorageEntry, wit.Error],
	err error,
) {
	values := make([]bool, 0)
	position := len(values) + 1
	_ = values[position]
	return wit.Result[*wit.StorageEntry, wit.Error]{}, nil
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
	result wit.Result[*wit.ProcessChunk, wit.Error],
	err error,
) {
	if child.entered != nil {
		child.entered <- struct{}{}
		<-child.release
	}
	if child.reads == child.chunks {
		return wit.Result[*wit.ProcessChunk, wit.Error]{}, nil
	}
	child.reads++
	var chunk wit.ProcessChunk = wit.ProcessChunkStdout{Value: []uint8{1}}
	return wit.Result[*wit.ProcessChunk, wit.Error]{Ok: &chunk}, nil
}

func (child *childFake) Wait(
	context.Context,
) (
	result wit.Result[int32, wit.Error],
	err error,
) {
	return wit.Result[int32, wit.Error]{}, nil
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
	wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	return wit.Result[wit.ProcessChild, wit.Error]{Ok: fake.child}, nil
}

type clockFake struct{}

func (clockFake) Now(
	context.Context,
) (
	datetime wit.WallClockDatetime,
	err error,
) {
	return wit.WallClockDatetime{}, nil
}

func (clockFake) Resolution(
	context.Context,
) (
	datetime wit.WallClockDatetime,
	err error,
) {
	return wit.WallClockDatetime{}, nil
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
		imports.Calls = struct{ wit.Calls }{}
	}
	if imports.Constraints == nil {
		imports.Constraints = struct{ wit.Constraints }{}
	}
	if imports.Decorations == nil {
		imports.Decorations = struct{ wit.Decorations }{}
	}
	if imports.Events == nil {
		imports.Events = struct{ wit.Events }{}
	}
	if imports.Folders == nil {
		imports.Folders = struct{ wit.Folders }{}
	}
	if imports.Fs == nil {
		imports.Fs = struct{ wit.Fs }{}
	}
	if imports.Interop == nil {
		imports.Interop = struct{ wit.Interop }{}
	}
	if imports.Log == nil {
		imports.Log = struct{ wit.Log }{}
	}
	if imports.Migration == nil {
		imports.Migration = struct{ wit.Migration }{}
	}
	if imports.Net == nil {
		imports.Net = struct{ wit.Net }{}
	}
	if imports.Operations == nil {
		imports.Operations = struct{ wit.Operations }{}
	}
	if imports.Process == nil {
		imports.Process = struct{ wit.Process }{}
	}
	if imports.Secret == nil {
		imports.Secret = struct{ wit.Secret }{}
	}
	if imports.Settings == nil {
		imports.Settings = struct{ wit.Settings }{}
	}
	if imports.Spaces == nil {
		imports.Spaces = struct{ wit.Spaces }{}
	}
	if imports.Storage == nil {
		imports.Storage = struct{ wit.Storage }{}
	}
	if imports.Threads == nil {
		imports.Threads = struct{ wit.Threads }{}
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
	require.NoError(tb, err, "build the guest fixtures with make -C ../testdata/guests")
	return wasm
}

func newTestLoader(
	ctx context.Context,
	tb testing.TB,
) (
	linker loader.Loader,
) {
	tb.Helper()
	engine := wacogo.NewEngine(ctx)
	tb.Cleanup(func() { require.NoError(tb, engine.Close(ctx)) })
	linker, err := loader.New(ctx, engine, io.Discard)
	require.NoError(tb, err)
	tb.Cleanup(func() { require.NoError(tb, linker.Close(ctx)) })
	return linker
}

func compileFixture(
	ctx context.Context,
	tb testing.TB,
	linker loader.Loader,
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
	linker loader.Loader,
	module loader.Module,
	imports wit.Imports,
) (
	instance *running,
) {
	tb.Helper()
	built, err := New(ctx, linker, module, withHostBasics(imports), testAccount(tb))
	require.NoError(tb, err)
	instance = built.(*running)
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

func testContext() wit.Context {
	return wit.Context{
		HostId:     "local",
		SpaceId:    testSpaceID,
		SpaceRoot:  "/space",
		Origin:     wit.OriginAgent{Value: "claude"},
		DeadlineMs: 1000,
		TraceId:    "trace-1",
		Params:     []wit.Tuple2[string, string]{{F0: "k", F1: "v"}},
	}
}

func actionOutcome(
	tb testing.TB,
	results []any,
) (
	outcome wit.Result[wit.ActionResult, wit.Error],
) {
	tb.Helper()
	require.Len(tb, results, 1)
	outcome, ok := results[0].(wit.Result[wit.ActionResult, wit.Error])
	require.True(tb, ok, "result is %T", results[0])
	return outcome
}

type actionCase struct {
	name       string
	id         string
	values     string
	wantValue  string
	wantDenial wit.Denial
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
	denial := wit.DenialNeedsApproval{Value: "fs:read-write"}
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{
		Folders: folders,
		Fs:      fsFake{denial: denial},
	})
	results, err := instance.Call(ctx, "action", tt.id, testContext(), tt.values)
	require.NoError(t, err)
	outcome := actionOutcome(t, results)
	if tt.wantDenial != nil {
		require.True(t, outcome.Failed)
		require.Equal(t, wit.ErrorDenied{Value: tt.wantDenial}, outcome.Err)
		return
	}
	require.False(t, outcome.Failed)
	require.Equal(t, tt.wantValue, outcome.Ok.Value)
	if tt.id == "allocate" {
		require.Equal(t, [][2]string{{testSpaceID, tt.values}}, folders.allocated)
	}
}

func TestInstanceCallActionReturnsTypedResults(t *testing.T) {
	denial := wit.DenialNeedsApproval{Value: "fs:read-write"}
	tests := []actionCase{
		{name: "echo", id: "plain", wantValue: "plain"},
		{name: "host result flows back", id: "allocate", values: "repo", wantValue: "/allocated/repo"},
		{name: "denial variant flows back", id: "denied", wantDenial: denial},
	}
	for _, fixture := range fixtureNames() {
		runActionCases(t, fixture, tests)
	}
}

func runActionCases(
	t *testing.T,
	fixture string,
	tests []actionCase,
) {
	t.Helper()
	for _, tt := range tests {
		t.Run(fixture+"/"+tt.name, func(t *testing.T) { verifyAction(t, fixture, tt) })
	}
}

func TestInstanceCallEveryExport(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{})
	value := testContext()
	toolDone := wit.ToolOutcomeDone{Value: wit.ToolResult{Text: "tool", Images: []wit.Tuple2[string, []uint8]{}}}
	tests := []struct {
		name string
		args []any
		want []any
	}{
		{name: "activate", args: []any{value}, want: []any{wit.Result[wit.Unit, string]{}}},
		{name: "deactivate", want: []any{}},
		{name: "migrate", args: []any{uint32(1)}, want: []any{wit.Result[wit.Unit, string]{}}},
		{
			name: "on-event",
			args: []any{"id", "name", "{}", value},
			want: []any{wit.Result[wit.Unit, wit.Error]{}},
		},
		{
			name: "slot",
			args: []any{"files", []wit.Context{value, value}},
			want: []any{[][]wit.SlotItem{{}, {}}},
		},
		{
			name: "mcp-call",
			args: []any{"tool", "{}", value},
			want: []any{wit.Result[wit.ToolOutcome, wit.Error]{Ok: toolDone}},
		},
		{
			name: "serve",
			args: []any{"iface", "fn", "{}", value},
			want: []any{wit.Result[string, wit.Error]{Ok: "null"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := instance.Call(ctx, tt.name, tt.args...)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestInstanceCallRejectsBadCalls(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{})
	tests := []struct {
		name   string
		export string
		args   []any
		want   error
	}{
		{name: "unknown export", export: "teleport", want: ErrUnknownExport},
		{name: "missing argument", export: "migrate", want: crash.ErrArgument},
		{name: "wrong argument type", export: "migrate", args: []any{"one"}, want: crash.ErrArgument},
		{name: "extra argument", export: "deactivate", args: []any{1}, want: crash.ErrArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := instance.Call(ctx, tt.export, tt.args...)
			require.ErrorIs(t, err, tt.want)
			require.Nil(t, results)
			var crashed *crash.Error
			require.NotErrorAs(t, err, &crashed)
		})
	}
}

func TestInstanceChildResourceIsReadAndDropped(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	const chunks = 5
	child := &childFake{chunks: chunks}
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{Process: processFake{child: child}})
	results, err := instance.Call(ctx, "action", "block-read", testContext(), "")
	require.NoError(t, err)
	require.False(t, actionOutcome(t, results).Failed)
	require.Equal(t, chunks, child.reads)
	require.Equal(t, 1, child.drops)
	require.False(t, instance.Held())
}

func TestInstanceCloseReleasesOnlyItsOwnHandles(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	closing, surviving := &childFake{}, &childFake{}
	operation := &operationFake{}
	first := instantiateFixture(ctx, t, linker, module, wit.Imports{
		Process:    processFake{child: closing},
		Operations: operationsFake{operation: operation},
	})
	second := instantiateFixture(ctx, t, linker, module, wit.Imports{Process: processFake{child: surviving}})
	_, err := first.imports.Process.Run(ctx, wit.ProcessCommand{})
	require.NoError(t, err)
	_, err = first.imports.Operations.Start(ctx, "kind", "label", nil, nil)
	require.NoError(t, err)
	_, err = second.imports.Process.Run(ctx, wit.ProcessCommand{})
	require.NoError(t, err)
	require.NoError(t, first.Close(ctx))
	require.False(t, first.Held())
	require.Equal(t, 1, closing.kills)
	require.Equal(t, 1, closing.drops)
	require.Equal(t, 1, operation.drops)
	require.True(t, second.Held())
	require.Zero(t, surviving.kills)
	require.Zero(t, surviving.drops)
}

func TestInstanceCrashReleasesItsHandles(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	child := &childFake{}
	crashing := instantiateFixture(ctx, t, linker, module, wit.Imports{
		Process: processFake{child: child},
		Storage: storageFake{},
	})
	_, err := crashing.imports.Process.Run(ctx, wit.ProcessCommand{})
	require.NoError(t, err)
	_, err = crashing.Call(ctx, "action", "panic-import", testContext(), "")
	var crashed *crash.Error
	require.ErrorAs(t, err, &crashed)
	require.False(t, crashing.Held())
	require.Equal(t, 1, child.kills)
	require.Equal(t, 1, child.drops)
}

func TestInstanceBlockedImportDoesNotHoldOtherInstances(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	rust := compileFixture(ctx, t, linker, rustFixture)
	tinygo := compileFixture(ctx, t, linker, tinygoFixture)
	blocking := &childFake{entered: make(chan struct{}), release: make(chan struct{})}
	blocked := instantiateFixture(ctx, t, linker, rust, wit.Imports{Process: processFake{child: blocking}})
	sibling := instantiateFixture(ctx, t, linker, rust, wit.Imports{})
	other := instantiateFixture(ctx, t, linker, tinygo, wit.Imports{})
	finished := make(chan error, 1)
	go func() {
		_, err := blocked.Call(ctx, "action", "block-read", testContext(), "")
		finished <- err
	}()
	<-blocking.entered
	for _, instance := range []*running{sibling, other} {
		results, err := instance.Call(ctx, "action", "plain", testContext(), "")
		require.NoError(t, err)
		require.Equal(t, "plain", actionOutcome(t, results).Ok.Value)
	}
	close(blocking.release)
	require.NoError(t, <-finished)
}

func TestInstanceHostImportPanicIsAClassifiedCrash(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	crashing := instantiateFixture(ctx, t, linker, module, wit.Imports{Storage: storageFake{}})
	healthy := instantiateFixture(ctx, t, linker, module, wit.Imports{})
	_, err := crashing.Call(ctx, "action", "panic-import", testContext(), "")
	var crashed *crash.Error
	require.ErrorAs(t, err, &crashed)
	require.Equal(t, "action", crashed.Action)
	results, err := healthy.Call(ctx, "action", "plain", testContext(), "")
	require.NoError(t, err)
	require.Equal(t, "plain", actionOutcome(t, results).Ok.Value)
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

func TestInstanceRoutesHostCallsToItsOwnImports(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	firstFolders, secondFolders := &foldersFake{}, &foldersFake{}
	first := instantiateFixture(ctx, t, linker, module, wit.Imports{Folders: firstFolders})
	second := instantiateFixture(ctx, t, linker, module, wit.Imports{Folders: secondFolders})
	for _, call := range []struct {
		instance *running
		hint     string
	}{{first, "one"}, {second, "two"}, {first, "three"}} {
		_, err := call.instance.Call(ctx, "action", "allocate", testContext(), call.hint)
		require.NoError(t, err)
	}
	require.Equal(t, [][2]string{{testSpaceID, "one"}, {testSpaceID, "three"}}, firstFolders.allocated)
	require.Equal(t, [][2]string{{testSpaceID, "two"}}, secondFolders.allocated)
}

func FuzzInstanceCallRoundTripsWitValues(f *testing.F) {
	ctx := context.Background()
	linker := newTestLoader(ctx, f)
	module := compileFixture(ctx, f, linker, rustFixture)
	instance := instantiateFixture(ctx, f, linker, module, wit.Imports{})
	f.Add("plain", "hint", uint8(0), uint64(0))
	f.Add("", "", uint8(1), uint64(1))
	f.Add("unicode é世\U0001f600", "\x00", uint8(2), uint64(1<<63))
	f.Add("long", string(bytes.Repeat([]byte("x"), 4096)), uint8(3), ^uint64(0))
	f.Fuzz(func(
		t *testing.T,
		id string,
		hint string,
		origin uint8,
		deadline uint64,
	) {
		verifyEcho(ctx, t, instance, id, hint, origin, deadline)
	})
}

func verifyEcho(
	ctx context.Context,
	t *testing.T,
	instance Instance,
	id string,
	hint string,
	origin uint8,
	deadline uint64,
) {
	t.Helper()
	if !utf8.ValidString(id) || !utf8.ValidString(hint) {
		return
	}
	value := testContext()
	value.TraceId = hint
	value.DeadlineMs = deadline
	value.Origin = fuzzOrigin(origin, hint)
	value.Params = []wit.Tuple2[string, string]{{F0: id, F1: hint}}
	echoed := "echo:" + id
	results, err := instance.Call(ctx, "action", echoed, value, hint)
	require.NoError(t, err)
	outcome := actionOutcome(t, results)
	require.False(t, outcome.Failed)
	require.Equal(t, echoed, outcome.Ok.Value)
}

func fuzzOrigin(
	selector uint8,
	text string,
) (
	origin wit.Origin,
) {
	switch selector % 4 {
	case 0:
		return wit.OriginUser{}
	case 1:
		return wit.OriginAgent{Value: text}
	case 2:
		return wit.OriginEvent{Value: text}
	}
	return wit.OriginPage{Value: text}
}

type operationFake struct {
	wit.OperationsOperation
	drops int
}

func (operation *operationFake) Drop(context.Context) (err error) {
	operation.drops++
	return nil
}

type operationsFake struct {
	wit.Operations
	operation *operationFake
}

func (fake operationsFake) Start(
	context.Context,
	string,
	string,
	*string,
	*string,
) (
	result wit.Result[wit.OperationsOperation, wit.Error],
	err error,
) {
	return wit.Result[wit.OperationsOperation, wit.Error]{Ok: fake.operation}, nil
}
