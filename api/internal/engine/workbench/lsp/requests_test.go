package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

const (
	cwd            = "/threads/one"
	tree           = "/tree"
	goFile         = "/tree/main.go"
	relGoFile      = "pkg/util.go"
	testTimeout    = 5 * time.Second
	wedgedTimeout  = time.Millisecond
	nullResult     = `null`
	locationOneRaw = `[{"uri":"file:///tree/pkg/target.go","range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}}}]`
)

type call struct {
	method string
	params any
}

type fakeServer struct {
	mu          sync.Mutex
	result      json.RawMessage
	reqErr      error
	notErr      error
	spawnErr    error
	wedged      bool
	reqCalls    []call
	notCalls    []call
	diagFn      func(domlsp.DiagnosticsEvent)
	closedN     int
	byMethod    map[string]json.RawMessage
	errByMethod map[string]error
	semTok      semtok.Support
	commands    map[string]bool
	cmdEdits    []json.RawMessage
}

func newFakeServer(
	result string,
) *fakeServer {
	return &fakeServer{result: json.RawMessage(result)}
}

func (f *fakeServer) Request(
	ctx context.Context,
	method string,
	params any,
) (
	raw json.RawMessage,
	err error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reqCalls = append(f.reqCalls, call{method: method, params: params})
	if f.wedged {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err, ok := f.errByMethod[method]; ok {
		return nil, err
	}
	if raw, ok := f.byMethod[method]; ok {
		return raw, f.reqErr
	}
	return f.result, f.reqErr
}

func (f *fakeServer) SemanticTokens() semtok.Support {
	return f.semTok
}

func (f *fakeServer) CanExecute(
	command string,
) bool {
	return f.commands[command]
}

func (f *fakeServer) ExecuteCommand(
	ctx context.Context,
	params any,
) (
	result json.RawMessage,
	edits []json.RawMessage,
	err error,
) {
	result, err = f.Request(ctx, "workspace/executeCommand", params)
	return result, f.cmdEdits, err
}

func (f *fakeServer) Notify(
	_ context.Context,
	method string,
	params any,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notCalls = append(f.notCalls, call{method: method, params: params})
	return f.notErr
}

func (f *fakeServer) Initialize(
	_ context.Context,
	_ string,
) error {
	return nil
}

func (f *fakeServer) OnDiagnostics(
	fn func(domlsp.DiagnosticsEvent),
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.diagFn = fn
}

func (f *fakeServer) OnExit(
	_ func(),
) {
}

func (f *fakeServer) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closedN++
	return nil
}

func (f *fakeServer) requests() []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]call(nil), f.reqCalls...)
}

func (f *fakeServer) notifies() []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]call(nil), f.notCalls...)
}

func (f *fakeServer) diagCallback() func(domlsp.DiagnosticsEvent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.diagFn
}

func (f *fakeServer) closeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closedN
}

type rig struct {
	fake     *fakeServer
	requests *requests[*fakeServer]
	docs     *documentSync[*fakeServer]
	diag     *diagnostics
	tokens   *semanticTokens[*fakeServer]
	commands *executeCommand[*fakeServer]
	mu       sync.Mutex
	spawns   int
}

func (r *rig) spawnCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.spawns
}

func newRig(
	fake *fakeServer,
) (rg *rig) {
	rg = &rig{fake: fake}
	reg := registry.New(nil)
	mgr := manager.New(reg, rg.spawn, manager.WithLookPath(foundOnPath))
	rg.requests = &requests[*fakeServer]{reg: reg, mgr: mgr, timeout: testTimeout}
	rg.docs = &documentSync[*fakeServer]{served: rg.requests, versions: make(map[string]int)}
	rg.diag = newDiagnostics()
	rg.tokens = &semanticTokens[*fakeServer]{served: rg.requests}
	rg.commands = &executeCommand[*fakeServer]{served: rg.requests}
	mgr.OnDiagnostics(rg.diag.record)
	mgr.OnReleaseEmpty(func(emptied string) {
		rg.diag.evict(emptied)
		rg.docs.evict(emptied)
	})
	return rg
}

func foundOnPath(
	command string,
) (
	path string,
	err error,
) {
	return "/usr/bin/" + command, nil
}

func (r *rig) spawn(
	_ context.Context,
	_ registry.ServerSpec,
	_ string,
) (
	srv *fakeServer,
	err error,
) {
	r.mu.Lock()
	r.spawns++
	r.mu.Unlock()
	if r.fake.spawnErr != nil {
		return nil, r.fake.spawnErr
	}
	return r.fake, nil
}

func pos() domlsp.Position {
	return domlsp.Position{Line: 2, Character: 5}
}

func as[T any](
	t *testing.T,
	v any,
) (got T) {
	t.Helper()
	got, ok := v.(T)
	require.Truef(t, ok, "got %T, want %T", v, got)
	return got
}

func methodsOf(
	calls []call,
) (methods []string) {
	for _, c := range calls {
		methods = append(methods, c.method)
	}
	return methods
}

func filePaths(
	locs []domlsp.Location,
) (paths []string) {
	for _, loc := range locs {
		paths = append(paths, loc.FilePath)
	}
	return paths
}

func TestRequests_ForwardEachMethodAndPassTheResultThrough(t *testing.T) {
	ctx := context.Background()
	var got json.RawMessage
	tests := []struct {
		name   string
		result string
		method string
		run    func(r *requests[*fakeServer]) error
	}{
		{"completion", `{"items":[{"label":"Foo"}]}`, "textDocument/completion", func(r *requests[*fakeServer]) (err error) {
			got, err = r.Completion(ctx, cwd, tree, goFile, pos())
			return err
		}},
		{"hover", `{"contents":"doc"}`, "textDocument/hover", func(r *requests[*fakeServer]) (err error) {
			got, err = r.Hover(ctx, cwd, tree, goFile, pos())
			return err
		}},
		{"signature help", `{"signatures":[]}`, "textDocument/signatureHelp", func(r *requests[*fakeServer]) (err error) {
			got, err = r.SignatureHelp(ctx, cwd, tree, goFile, pos())
			return err
		}},
		{"document symbol", `[{"name":"Foo","kind":12}]`, "textDocument/documentSymbol", func(r *requests[*fakeServer]) (err error) {
			got, err = r.DocumentSymbol(ctx, cwd, tree, goFile)
			return err
		}},
		{"formatting", `[]`, "textDocument/formatting", func(r *requests[*fakeServer]) (err error) {
			got, err = r.Formatting(ctx, cwd, tree, goFile, domlsp.FormattingOptions{TabSize: 4})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeServer(tt.result)
			r := newRig(fake)

			require.NoError(t, tt.run(r.requests))

			assert.JSONEq(t, tt.result, string(got))
			reqs := fake.requests()
			require.Len(t, reqs, 1)
			assert.Equal(t, tt.method, reqs[0].method)
		})
	}
}

func TestFormatting_SendsTheOptions(t *testing.T) {
	fake := newFakeServer(`[]`)
	r := newRig(fake)

	_, err := r.requests.Formatting(context.Background(), cwd, tree, goFile,
		domlsp.FormattingOptions{TabSize: 4, InsertSpaces: true})

	require.NoError(t, err)
	opts := as[map[string]any](t, as[map[string]any](t, fake.requests()[0].params)["options"])
	assert.Equal(t, 4, opts["tabSize"])
	assert.Equal(t, true, opts["insertSpaces"])
}

func TestRequests_AskForTheAbsoluteDocumentURI(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		run  func(r *requests[*fakeServer]) error
	}{
		{"definition", func(r *requests[*fakeServer]) error {
			_, err := r.Definition(ctx, cwd, tree, relGoFile, pos())
			return err
		}},
		{"references", func(r *requests[*fakeServer]) error {
			_, err := r.References(ctx, cwd, tree, relGoFile, pos())
			return err
		}},
		{"completion", func(r *requests[*fakeServer]) error {
			_, err := r.Completion(ctx, cwd, tree, relGoFile, pos())
			return err
		}},
		{"hover", func(r *requests[*fakeServer]) error {
			_, err := r.Hover(ctx, cwd, tree, relGoFile, pos())
			return err
		}},
		{"rename", func(r *requests[*fakeServer]) error {
			_, err := r.Rename(ctx, cwd, tree, relGoFile, pos(), "X")
			return err
		}},
		{"document symbol", func(r *requests[*fakeServer]) error {
			_, err := r.DocumentSymbol(ctx, cwd, tree, relGoFile)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeServer(nullResult)
			r := newRig(fake)

			require.NoError(t, tt.run(r.requests))

			params := as[map[string]any](t, fake.requests()[0].params)
			doc := as[map[string]any](t, params["textDocument"])
			assert.Equal(t, "file:///tree/pkg/util.go", doc["uri"])
		})
	}
}

func TestLocations_AreWorkspaceRelativeUnlessOutsideTheWorktree(t *testing.T) {
	const rangeJSON = `"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}}`
	ctx := context.Background()
	var got []domlsp.Location
	tests := []struct {
		name   string
		result string
		run    func(r *requests[*fakeServer]) error
		want   []string
	}{
		{"definition inside", locationOneRaw, func(r *requests[*fakeServer]) (err error) {
			got, err = r.Definition(ctx, cwd, tree, relGoFile, pos())
			return err
		}, []string{"pkg/target.go"}},
		{"definition outside", `[{"uri":"file:///usr/local/go/src/fmt/print.go",` + rangeJSON + `}]`, func(r *requests[*fakeServer]) (err error) {
			got, err = r.Definition(ctx, cwd, tree, relGoFile, pos())
			return err
		}, []string{"/usr/local/go/src/fmt/print.go"}},
		{"references", `[{"uri":"file:///tree/a.go",` + rangeJSON + `},{"uri":"file:///tree/pkg/b.go",` + rangeJSON + `}]`, func(r *requests[*fakeServer]) (err error) {
			got, err = r.References(ctx, cwd, tree, relGoFile, pos())
			return err
		}, []string{"a.go", "pkg/b.go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(newFakeServer(tt.result))

			require.NoError(t, tt.run(r.requests))

			assert.Equal(t, tt.want, filePaths(got))
		})
	}
}

func TestRename_ReturnsWorkspaceRelativeChangeKeys(t *testing.T) {
	r := newRig(newFakeServer(
		`{"changes":{"file:///tree/pkg/a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":3}},"newText":"X"}]}}`,
	))

	edit, err := r.requests.Rename(context.Background(), cwd, tree, relGoFile, pos(), "X")

	require.NoError(t, err)
	edits, ok := edit.Changes["pkg/a.go"]
	require.True(t, ok, "change keys must be workspace-relative")
	require.Len(t, edits, 1)
	assert.Equal(t, "X", edits[0].NewText)
}

func TestRename_WithoutChangesKeepsTheEdit(t *testing.T) {
	r := newRig(newFakeServer(`{}`))

	edit, err := r.requests.Rename(context.Background(), cwd, tree, relGoFile, pos(), "X")

	require.NoError(t, err)
	assert.Empty(t, edit.Changes)
}

func TestRequests_AreRefNeutral(t *testing.T) {
	const rounds = 4
	fake := newFakeServer(`{"items":[]}`)
	r := newRig(fake)

	for range rounds {
		_, err := r.requests.Completion(context.Background(), cwd, tree, goFile, pos())
		require.NoError(t, err)
	}

	assert.Equal(t, rounds, r.spawnCount(), "each request spawns a fresh warm server")
	assert.Equal(t, rounds, fake.closeCount(), "each request tears the server down again")
}

func TestRequests_FailuresCarryTheMethod(t *testing.T) {
	tests := []struct {
		name  string
		setup func(f *fakeServer)
	}{
		{"server error", func(f *fakeServer) { f.reqErr = errors.New("boom") }},
		{"spawn error", func(f *fakeServer) { f.spawnErr = errors.New("spawn failed") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeServer(nullResult)
			tt.setup(fake)
			r := newRig(fake)

			_, err := r.requests.Completion(context.Background(), cwd, tree, goFile, pos())

			require.Error(t, err)
			assert.Contains(t, err.Error(), "lsp: textDocument/completion")
		})
	}
}

func TestRequests_UnsupportedFileAnswersEmptyWithoutError(t *testing.T) {
	fake := newFakeServer(`{"items":[]}`)
	r := newRig(fake)

	raw, err := r.requests.Hover(context.Background(), cwd, tree, "/tree/notes.unknownext", pos())
	require.NoError(t, err)
	assert.Nil(t, raw)

	locs, err := r.requests.Definition(context.Background(), cwd, tree, "/tree/notes.unknownext", pos())
	require.NoError(t, err)
	assert.Nil(t, locs)

	assert.Empty(t, fake.requests())
	assert.Equal(t, 0, r.spawnCount())
}

func TestRequests_TimeOutOnAWedgedServer(t *testing.T) {
	fake := newFakeServer(nullResult)
	fake.wedged = true
	r := newRig(fake)
	r.requests.timeout = wedgedTimeout

	_, err := r.requests.Completion(context.Background(), cwd, tree, goFile, pos())

	require.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestAbsFilePath(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		want     string
	}{
		{"relative", "main.go", "/tree/main.go"},
		{"nested", "pkg/util.go", "/tree/pkg/util.go"},
		{"absolute", "/already/abs.go", "/already/abs.go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, absFilePath(tree, tt.filePath))
		})
	}
}
