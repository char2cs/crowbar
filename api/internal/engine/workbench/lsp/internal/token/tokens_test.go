package token_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

const (
	methodFull  = "textDocument/semanticTokens/full"
	methodDelta = "textDocument/semanticTokens/full/delta"
)

func supportFor(
	t *testing.T,
	options string,
) semtok.Support {
	t.Helper()
	return semtok.FromCapabilities(json.RawMessage(`{"semanticTokensProvider":{` +
		`"legend":{"tokenTypes":["keyword","function"],"tokenModifiers":[]},` + options + `}}`))
}

func TestSemanticTokens_FullIsRemappedToTheCanonicalLegend(t *testing.T) {
	fake := fixture.NewServer(`{"resultId":"1","data":[0,0,4,0,0, 0,5,3,1,0]}`)
	fake.SemTok = supportFor(t, `"full":true`)
	r := fixture.NewRig(fake)

	got, err := r.Tokens.SemanticTokens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "")

	require.NoError(t, err)
	assert.JSONEq(t, `{"resultId":"1","data":[0,0,4,15,0,0,5,3,12,0]}`, string(got))
	assert.Equal(t, methodFull, fake.Requests()[0].Method)
}

func TestSemanticTokens_DeltaWhenTheServerSupportsIt(t *testing.T) {
	fake := fixture.NewServer(`null`)
	fake.ByMethod = map[string]json.RawMessage{
		methodDelta: json.RawMessage(`{"resultId":"2","edits":[{"start":3,"deleteCount":1,"data":[1]}]}`),
	}
	fake.SemTok = supportFor(t, `"full":{"delta":true}`)
	r := fixture.NewRig(fake)

	got, err := r.Tokens.SemanticTokens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "1")

	require.NoError(t, err)
	assert.JSONEq(t, `{"resultId":"2","edits":[{"start":3,"deleteCount":1,"data":[12]}]}`, string(got))
	params := fixture.As[map[string]any](t, fake.Requests()[0].Params)
	assert.Equal(t, "1", params["previousResultId"])
}

func TestSemanticTokens_FallBackToFull(t *testing.T) {
	tests := []struct {
		name        string
		options     string
		previous    string
		byMethod    map[string]json.RawMessage
		errByMethod map[string]error
		wantMethods []string
		want        string
	}{
		{
			name:        "server has no delta support",
			options:     `"full":true`,
			previous:    "1",
			wantMethods: []string{methodFull},
			want:        `{"data":[]}`,
		},
		{
			name:        "no previous result id",
			options:     `"full":{"delta":true}`,
			previous:    "",
			wantMethods: []string{methodFull},
			want:        `{"data":[]}`,
		},
		{
			name:     "misaligned delta",
			options:  `"full":{"delta":true}`,
			previous: "2",
			byMethod: map[string]json.RawMessage{
				methodDelta: json.RawMessage(`{"edits":[{"start":0,"deleteCount":0,"data":[1,2]},{"start":10,"deleteCount":2}]}`),
				methodFull:  json.RawMessage(`{"resultId":"3","data":[0,0,1,1,0]}`),
			},
			wantMethods: []string{methodDelta, methodFull},
			want:        `{"resultId":"3","data":[0,0,1,12,0]}`,
		},
		{
			name:        "rejected delta",
			options:     `"full":{"delta":true}`,
			previous:    "stale",
			errByMethod: map[string]error{methodDelta: errors.New("rpc error -32602: unknown resultId")},
			wantMethods: []string{methodDelta, methodFull},
			want:        `{"data":[]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fixture.NewServer(`{"data":[]}`)
			fake.ByMethod = tt.byMethod
			fake.ErrByMethod = tt.errByMethod
			fake.SemTok = supportFor(t, tt.options)
			r := fixture.NewRig(fake)

			got, err := r.Tokens.SemanticTokens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, tt.previous)

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
			assert.Equal(t, tt.wantMethods, fixture.MethodsOf(fake.Requests()))
		})
	}
}

func TestSemanticTokens_DeltaFailureWithCancelledContextIsReturned(t *testing.T) {
	fake := fixture.NewServer(`{"data":[]}`)
	fake.ErrByMethod = map[string]error{methodDelta: context.Canceled}
	fake.SemTok = supportFor(t, `"full":{"delta":true}`)
	r := fixture.NewRig(fake)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := r.Tokens.SemanticTokens(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "1")

	require.Error(t, err)
}

func TestSemanticTokens_ServerErrorPropagates(t *testing.T) {
	fake := fixture.NewServer(`{"data":[]}`)
	fake.ErrByMethod = map[string]error{methodFull: errors.New("boom")}
	fake.SemTok = supportFor(t, `"full":true`)
	r := fixture.NewRig(fake)

	_, err := r.Tokens.SemanticTokens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: semantic tokens")
}

func TestSemanticTokens_UnsupportedAnswersNil(t *testing.T) {
	fake := fixture.NewServer(`{"data":[1]}`)
	r := fixture.NewRig(fake)

	got, err := r.Tokens.SemanticTokens(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "")
	require.NoError(t, err)
	assert.Nil(t, got)

	got, err = r.Tokens.SemanticTokensRange(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, domlsp.Range{})
	require.NoError(t, err)
	assert.Nil(t, got)
	assert.Empty(t, fake.Requests())
}

func TestSemanticTokensRange_ForwardsTheRange(t *testing.T) {
	fake := fixture.NewServer(`{"data":[2,0,3,0,0]}`)
	fake.SemTok = supportFor(t, `"range":true`)
	r := fixture.NewRig(fake)

	rng := domlsp.Range{Start: domlsp.Position{Line: 2}, End: domlsp.Position{Line: 40}}
	got, err := r.Tokens.SemanticTokensRange(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, rng)

	require.NoError(t, err)
	assert.JSONEq(t, `{"data":[2,0,3,15,0]}`, string(got))
	req := fake.Requests()[0]
	assert.Equal(t, "textDocument/semanticTokens/range", req.Method)
	assert.Contains(t, fixture.As[map[string]any](t, req.Params), "range")
}

func TestSemanticTokensRange_ServerErrorPropagates(t *testing.T) {
	fake := fixture.NewServer(`{"data":[]}`)
	fake.ReqErr = errors.New("boom")
	fake.SemTok = supportFor(t, `"range":true`)
	r := fixture.NewRig(fake)

	_, err := r.Tokens.SemanticTokensRange(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, domlsp.Range{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: semantic tokens range")
}
