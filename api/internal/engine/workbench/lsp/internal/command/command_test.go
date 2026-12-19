package command_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
)

func TestExecuteCommand_ForwardsTheCommandAndRelativizesItsEdits(t *testing.T) {
	fake := fixture.NewServer(`{"ok":true}`)
	fake.Commands = map[string]bool{"gopls.tidy": true}
	fake.CmdEdits = []json.RawMessage{json.RawMessage(`{"changes":{"file:///tree/go.mod":[]}}`)}
	r := fixture.NewRig(fake)
	args := json.RawMessage(`[{"URI":"file:///tree/go.mod"}]`)

	got, err := r.Commands.ExecuteCommand(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "gopls.tidy", args)

	require.NoError(t, err)
	assert.JSONEq(t, `{"ok":true}`, string(got.Result))
	require.Len(t, got.Edits, 1)
	assert.JSONEq(t, `{"changes":{"go.mod":[]}}`, string(got.Edits[0]))
	params := fixture.As[map[string]any](t, fake.Requests()[0].Params)
	assert.Equal(t, "gopls.tidy", params["command"])
	assert.JSONEq(t, string(args), string(fixture.As[json.RawMessage](t, params["arguments"])))
}

func TestExecuteCommand_WithoutArgumentsSendsNone(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	fake.Commands = map[string]bool{"x.run": true}
	r := fixture.NewRig(fake)

	got, err := r.Commands.ExecuteCommand(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "x.run", nil)

	require.NoError(t, err)
	assert.Empty(t, got.Edits)
	assert.NotContains(t, fixture.As[map[string]any](t, fake.Requests()[0].Params), "arguments")
}

func TestExecuteCommand_RejectsACommandTheServerDoesNotRun(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)

	_, err := r.Commands.ExecuteCommand(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "java.show.references", nil)

	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	assert.Empty(t, fake.Requests())
}

func TestExecuteCommand_ServerErrorPropagates(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	fake.Commands = map[string]bool{"x.run": true}
	fake.ReqErr = errors.New("boom")
	r := fixture.NewRig(fake)

	_, err := r.Commands.ExecuteCommand(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "x.run", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: execute command x.run")
}

func TestExecuteCommand_UnsupportedFileAnswersEmpty(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)

	got, err := r.Commands.ExecuteCommand(context.Background(), fixture.Cwd, fixture.Tree, "/tree/notes.unknownext", "x.run", nil)

	require.NoError(t, err)
	assert.Empty(t, got.Edits)
	assert.Empty(t, fake.Requests())
}

func TestCodeAction_ForwardsDiagnosticsAndRelativizesEdits(t *testing.T) {
	fake := fixture.NewServer(`[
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
	fake.Commands = map[string]bool{"gopls.run": true}
	r := fixture.NewRig(fake)
	diags := json.RawMessage(`[{"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}},"message":"unused"}]`)

	got, err := r.Commands.CodeAction(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, domlsp.Range{}, diags)

	require.NoError(t, err)
	req := fake.Requests()[0]
	assert.Equal(t, "textDocument/codeAction", req.Method)
	ctxParam := fixture.As[map[string]any](t, fixture.As[map[string]any](t, req.Params)["context"])
	assert.JSONEq(t, string(diags), string(fixture.As[json.RawMessage](t, ctxParam["diagnostics"])))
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
	fake := fixture.NewServer(`[
		{"range":{},"command":{"title":"run test","command":"gopls.test","arguments":[1]}},
		{"range":{},"command":{"title":"3 references","command":"java.show.references","arguments":[2]}},
		{"range":{},"data":7}
	]`)
	fake.Commands = map[string]bool{"gopls.test": true}
	r := fixture.NewRig(fake)

	got, err := r.Commands.CodeLens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile)
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"range":{},"command":{"title":"run test","command":"gopls.test","arguments":[1]}},
		{"range":{},"command":{"title":"3 references","command":""}},
		{"range":{},"data":7}
	]`, string(got))

	fake.Result = json.RawMessage(`{"range":{},"command":{"title":"2 impls","command":"client.impls"}}`)
	got, err = r.Commands.CodeLensResolve(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, json.RawMessage(`{"range":{},"data":7}`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"range":{},"command":{"title":"2 impls","command":""}}`, string(got))
	assert.Equal(t, []string{"textDocument/codeLens", "codeLens/resolve"}, fixture.MethodsOf(fake.Requests()))
}

func TestCommandRequests_EmptyResultAnswersNil(t *testing.T) {
	fake := fixture.NewServer(``)
	r := fixture.NewRig(fake)

	got, err := r.Commands.CodeLens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile)

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestCommandRequests_ServerErrorPropagates(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	fake.ReqErr = errors.New("boom")
	r := fixture.NewRig(fake)

	_, err := r.Commands.CodeLens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: textDocument/codeLens")
}
