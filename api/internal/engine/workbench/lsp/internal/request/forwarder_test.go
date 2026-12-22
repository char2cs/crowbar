package request_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
)

func TestRequests_ForwardEachMethodAndPassTheResultThrough(t *testing.T) {
	ctx := context.Background()
	var got json.RawMessage
	tests := []struct {
		name   string
		result string
		method string
		run    func(r *request.Forwarder[*Server]) error
	}{
		{"completion", `{"items":[{"label":"Foo"}]}`, "textDocument/completion", func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.Completion(ctx, Cwd, Tree, GoFile, Pos())
			return err
		}},
		{"hover", `{"contents":"doc"}`, "textDocument/hover", func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.Hover(ctx, Cwd, Tree, GoFile, Pos())
			return err
		}},
		{"signature help", `{"signatures":[]}`, "textDocument/signatureHelp", func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.SignatureHelp(ctx, Cwd, Tree, GoFile, Pos())
			return err
		}},
		{"document symbol", `[{"name":"Foo","kind":12}]`, "textDocument/documentSymbol", func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.DocumentSymbol(ctx, Cwd, Tree, GoFile)
			return err
		}},
		{"formatting", `[]`, "textDocument/formatting", func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.Formatting(ctx, Cwd, Tree, GoFile, domlsp.FormattingOptions{TabSize: 4})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := NewServer(tt.result)
			r := NewRig(fake)

			require.NoError(t, tt.run(r.Requests))

			assert.JSONEq(t, tt.result, string(got))
			reqs := fake.Requests()
			require.Len(t, reqs, 1)
			assert.Equal(t, tt.method, reqs[0].Method)
		})
	}
}

func TestFormatting_SendsTheOptions(t *testing.T) {
	fake := NewServer(`[]`)
	r := NewRig(fake)

	_, err := r.Requests.Formatting(context.Background(), Cwd, Tree, GoFile,
		domlsp.FormattingOptions{TabSize: 4, InsertSpaces: true})

	require.NoError(t, err)
	opts := As[map[string]any](t, As[map[string]any](t, fake.Requests()[0].Params)["options"])
	assert.Equal(t, 4, opts["tabSize"])
	assert.Equal(t, true, opts["insertSpaces"])
}

func TestRequests_AskForTheAbsoluteDocumentURI(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		want     string
	}{
		{"relative", "main.go", "file:///tree/main.go"},
		{"nested", RelGoFile, "file:///tree/pkg/util.go"},
		{"absolute", "/already/abs.go", "file:///already/abs.go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := NewServer(NullResult)
			r := NewRig(fake)

			_, err := r.Requests.Completion(context.Background(), Cwd, Tree, tt.filePath, Pos())

			require.NoError(t, err)
			params := As[map[string]any](t, fake.Requests()[0].Params)
			doc := As[map[string]any](t, params["textDocument"])
			assert.Equal(t, tt.want, doc["uri"])
		})
	}
}

func TestLocations_AreWorkspaceRelativeUnlessOutsideTheWorktree(t *testing.T) {
	const rangeJSON = `"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}}`
	ctx := context.Background()
	var got []span.Location
	tests := []struct {
		name   string
		result string
		run    func(r *request.Forwarder[*Server]) error
		want   []string
	}{
		{"definition inside", LocationOneRaw, func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.Definition(ctx, Cwd, Tree, RelGoFile, Pos())
			return err
		}, []string{"pkg/target.go"}},
		{"definition outside", `[{"uri":"file:///usr/local/go/src/fmt/print.go",` + rangeJSON + `}]`, func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.Definition(ctx, Cwd, Tree, RelGoFile, Pos())
			return err
		}, []string{"/usr/local/go/src/fmt/print.go"}},
		{"references", `[{"uri":"file:///tree/a.go",` + rangeJSON + `},{"uri":"file:///tree/pkg/b.go",` + rangeJSON + `}]`, func(r *request.Forwarder[*Server]) (err error) {
			got, err = r.References(ctx, Cwd, Tree, RelGoFile, Pos())
			return err
		}, []string{"a.go", "pkg/b.go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRig(NewServer(tt.result))

			require.NoError(t, tt.run(r.Requests))

			assert.Equal(t, tt.want, FilePaths(got))
		})
	}
}

func TestRename_ReturnsWorkspaceRelativeChangeKeys(t *testing.T) {
	r := NewRig(NewServer(
		`{"changes":{"file:///tree/pkg/a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":3}},"newText":"X"}]}}`,
	))

	edit, err := r.Requests.Rename(context.Background(), Cwd, Tree, RelGoFile, Pos(), "X")

	require.NoError(t, err)
	edits, ok := edit.Changes["pkg/a.go"]
	require.True(t, ok, "change keys must be workspace-relative")
	require.Len(t, edits, 1)
	assert.Equal(t, "X", edits[0].NewText)
}

func TestRename_WithoutChangesKeepsTheEdit(t *testing.T) {
	r := NewRig(NewServer(`{}`))

	edit, err := r.Requests.Rename(context.Background(), Cwd, Tree, RelGoFile, Pos(), "X")

	require.NoError(t, err)
	assert.Empty(t, edit.Changes)
}

func TestRequests_AreRefNeutral(t *testing.T) {
	const rounds = 4
	fake := NewServer(`{"items":[]}`)
	r := NewRig(fake)

	for range rounds {
		_, err := r.Requests.Completion(context.Background(), Cwd, Tree, GoFile, Pos())
		require.NoError(t, err)
	}

	assert.Equal(t, rounds, r.SpawnCount(), "each request spawns a fresh warm server")
	assert.Equal(t, rounds, fake.CloseCount(), "each request tears the server down again")
}

func TestRequests_FailuresCarryTheMethod(t *testing.T) {
	tests := []struct {
		name  string
		setup func(f *Server)
	}{
		{"server error", func(f *Server) { f.ReqErr = errors.New("boom") }},
		{"spawn error", func(f *Server) { f.SpawnErr = errors.New("spawn failed") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := NewServer(NullResult)
			tt.setup(fake)
			r := NewRig(fake)

			_, err := r.Requests.Completion(context.Background(), Cwd, Tree, GoFile, Pos())

			require.Error(t, err)
			assert.Contains(t, err.Error(), "lsp: textDocument/completion")
		})
	}
}
