package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestExecuteCommand_ForwardsTheCommandAndRelativizesItsEdits(t *testing.T) {
	fake := newFakeServer(`{"ok":true}`)
	fake.commands = map[string]bool{"gopls.tidy": true}
	fake.cmdEdits = []json.RawMessage{json.RawMessage(`{"changes":{"file:///tree/go.mod":[]}}`)}
	r := newRig(fake)
	args := json.RawMessage(`[{"URI":"file:///tree/go.mod"}]`)

	got, err := r.commands.ExecuteCommand(context.Background(), cwd, tree, goFile, "gopls.tidy", args)

	require.NoError(t, err)
	assert.JSONEq(t, `{"ok":true}`, string(got.Result))
	require.Len(t, got.Edits, 1)
	assert.JSONEq(t, `{"changes":{"go.mod":[]}}`, string(got.Edits[0]))
	params := as[map[string]any](t, fake.requests()[0].params)
	assert.Equal(t, "gopls.tidy", params["command"])
	assert.JSONEq(t, string(args), string(as[json.RawMessage](t, params["arguments"])))
}

func TestExecuteCommand_WithoutArgumentsSendsNone(t *testing.T) {
	fake := newFakeServer(nullResult)
	fake.commands = map[string]bool{"x.run": true}
	r := newRig(fake)

	got, err := r.commands.ExecuteCommand(context.Background(), cwd, tree, goFile, "x.run", nil)

	require.NoError(t, err)
	assert.Empty(t, got.Edits)
	assert.NotContains(t, as[map[string]any](t, fake.requests()[0].params), "arguments")
}

func TestExecuteCommand_RejectsACommandTheServerDoesNotRun(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)

	_, err := r.commands.ExecuteCommand(context.Background(), cwd, tree, goFile, "java.show.references", nil)

	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	assert.Empty(t, fake.requests())
}

func TestExecuteCommand_ServerErrorPropagates(t *testing.T) {
	fake := newFakeServer(nullResult)
	fake.commands = map[string]bool{"x.run": true}
	fake.reqErr = errors.New("boom")
	r := newRig(fake)

	_, err := r.commands.ExecuteCommand(context.Background(), cwd, tree, goFile, "x.run", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: execute command x.run")
}

func TestExecuteCommand_UnsupportedFileAnswersEmpty(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)

	got, err := r.commands.ExecuteCommand(context.Background(), cwd, tree, "/tree/notes.unknownext", "x.run", nil)

	require.NoError(t, err)
	assert.Empty(t, got.Edits)
	assert.Empty(t, fake.requests())
}

func TestCodeAction_ForwardsDiagnosticsAndRelativizesEdits(t *testing.T) {
	fake := newFakeServer(`[
		{"title":"Fix","kind":"quickfix","edit":{"changes":{"file:///tree/pkg/a.go":[
			{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":1}},"newText":"x"}
		]}}},
		{"title":"Organize","edit":{"documentChanges":[
			{"textDocument":{"uri":"file:///tree/main.go","version":3},"edits":[]}
		]}},
		{"title":"Run","command":"gopls.run"},
		{"title":"Show","command":"java.show.references"},
		{"title":"Both","edit":{"changes":{}},"command":{"title":"x","command":"client.only"}}
	]`)
	fake.commands = map[string]bool{"gopls.run": true}
	r := newRig(fake)
	diags := json.RawMessage(`[{"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}},"message":"unused"}]`)

	got, err := r.commands.CodeAction(context.Background(), cwd, tree, goFile, domlsp.Range{}, diags)

	require.NoError(t, err)
	req := fake.requests()[0]
	assert.Equal(t, "textDocument/codeAction", req.method)
	ctxParam := as[map[string]any](t, as[map[string]any](t, req.params)["context"])
	assert.JSONEq(t, string(diags), string(as[json.RawMessage](t, ctxParam["diagnostics"])))
	assert.JSONEq(t, `[
		{"title":"Fix","kind":"quickfix","edit":{"changes":{"pkg/a.go":[
			{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":1}},"newText":"x"}
		]}}},
		{"title":"Organize","edit":{"documentChanges":[
			{"textDocument":{"uri":"main.go","version":3},"edits":[]}
		]}},
		{"title":"Run","command":"gopls.run"},
		{"title":"Both","edit":{"changes":{}}}
	]`, string(got))
}

func TestCodeLens_OnlyOffersCommandsTheServerRuns(t *testing.T) {
	fake := newFakeServer(`[
		{"range":{},"command":{"title":"run test","command":"gopls.test","arguments":[1]}},
		{"range":{},"command":{"title":"3 references","command":"java.show.references","arguments":[2]}},
		{"range":{},"data":7}
	]`)
	fake.commands = map[string]bool{"gopls.test": true}
	r := newRig(fake)

	got, err := r.commands.CodeLens(context.Background(), cwd, tree, goFile)
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"range":{},"command":{"title":"run test","command":"gopls.test","arguments":[1]}},
		{"range":{},"command":{"title":"3 references","command":""}},
		{"range":{},"data":7}
	]`, string(got))

	fake.result = json.RawMessage(`{"range":{},"command":{"title":"2 impls","command":"client.impls"}}`)
	got, err = r.commands.CodeLensResolve(context.Background(), cwd, tree, goFile, json.RawMessage(`{"range":{},"data":7}`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"range":{},"command":{"title":"2 impls","command":""}}`, string(got))
	assert.Equal(t, []string{"textDocument/codeLens", "codeLens/resolve"}, methodsOf(fake.requests()))
}

func TestCommandRequests_EmptyResultAnswersNil(t *testing.T) {
	fake := newFakeServer(``)
	r := newRig(fake)

	got, err := r.commands.CodeLens(context.Background(), cwd, tree, goFile)

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestCommandRequests_ServerErrorPropagates(t *testing.T) {
	fake := newFakeServer(nullResult)
	fake.reqErr = errors.New("boom")
	r := newRig(fake)

	_, err := r.commands.CodeLens(context.Background(), cwd, tree, goFile)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: textDocument/codeLens")
}
