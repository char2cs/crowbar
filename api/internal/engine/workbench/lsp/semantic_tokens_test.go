package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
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
	fake := newFakeServer(`{"resultId":"1","data":[0,0,4,0,0, 0,5,3,1,0]}`)
	fake.semTok = supportFor(t, `"full":true`)
	r := newRig(fake)

	got, err := r.tokens.SemanticTokens(context.Background(), cwd, tree, goFile, "")

	require.NoError(t, err)
	assert.JSONEq(t, `{"resultId":"1","data":[0,0,4,15,0,0,5,3,12,0]}`, string(got))
	assert.Equal(t, methodFull, fake.requests()[0].method)
}

func TestSemanticTokens_DeltaWhenTheServerSupportsIt(t *testing.T) {
	fake := newFakeServer(`null`)
	fake.byMethod = map[string]json.RawMessage{
		methodDelta: json.RawMessage(`{"resultId":"2","edits":[{"start":3,"deleteCount":1,"data":[1]}]}`),
	}
	fake.semTok = supportFor(t, `"full":{"delta":true}`)
	r := newRig(fake)

	got, err := r.tokens.SemanticTokens(context.Background(), cwd, tree, goFile, "1")

	require.NoError(t, err)
	assert.JSONEq(t, `{"resultId":"2","edits":[{"start":3,"deleteCount":1,"data":[12]}]}`, string(got))
	params := as[map[string]any](t, fake.requests()[0].params)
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
			fake := newFakeServer(`{"data":[]}`)
			fake.byMethod = tt.byMethod
			fake.errByMethod = tt.errByMethod
			fake.semTok = supportFor(t, tt.options)
			r := newRig(fake)

			got, err := r.tokens.SemanticTokens(context.Background(), cwd, tree, goFile, tt.previous)

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
			assert.Equal(t, tt.wantMethods, methodsOf(fake.requests()))
		})
	}
}

func TestSemanticTokens_DeltaFailureWithCancelledContextIsReturned(t *testing.T) {
	fake := newFakeServer(`{"data":[]}`)
	fake.errByMethod = map[string]error{methodDelta: context.Canceled}
	fake.semTok = supportFor(t, `"full":{"delta":true}`)
	r := newRig(fake)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := r.tokens.SemanticTokens(ctx, cwd, tree, goFile, "1")

	require.Error(t, err)
}

func TestSemanticTokens_ServerErrorPropagates(t *testing.T) {
	fake := newFakeServer(`{"data":[]}`)
	fake.errByMethod = map[string]error{methodFull: errors.New("boom")}
	fake.semTok = supportFor(t, `"full":true`)
	r := newRig(fake)

	_, err := r.tokens.SemanticTokens(context.Background(), cwd, tree, goFile, "")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: semantic tokens")
}

func TestSemanticTokens_UnsupportedAnswersNil(t *testing.T) {
	fake := newFakeServer(`{"data":[1]}`)
	r := newRig(fake)

	got, err := r.tokens.SemanticTokens(context.Background(), cwd, tree, goFile, "")
	require.NoError(t, err)
	assert.Nil(t, got)

	got, err = r.tokens.SemanticTokensRange(context.Background(), cwd, tree, goFile, domlsp.Range{})
	require.NoError(t, err)
	assert.Nil(t, got)
	assert.Empty(t, fake.requests())
}

func TestSemanticTokensRange_ForwardsTheRange(t *testing.T) {
	fake := newFakeServer(`{"data":[2,0,3,0,0]}`)
	fake.semTok = supportFor(t, `"range":true`)
	r := newRig(fake)

	rng := domlsp.Range{Start: domlsp.Position{Line: 2}, End: domlsp.Position{Line: 40}}
	got, err := r.tokens.SemanticTokensRange(context.Background(), cwd, tree, goFile, rng)

	require.NoError(t, err)
	assert.JSONEq(t, `{"data":[2,0,3,15,0]}`, string(got))
	req := fake.requests()[0]
	assert.Equal(t, "textDocument/semanticTokens/range", req.method)
	assert.Contains(t, as[map[string]any](t, req.params), "range")
}

func TestSemanticTokensRange_ServerErrorPropagates(t *testing.T) {
	fake := newFakeServer(`{"data":[]}`)
	fake.reqErr = errors.New("boom")
	fake.semTok = supportFor(t, `"range":true`)
	r := newRig(fake)

	_, err := r.tokens.SemanticTokensRange(context.Background(), cwd, tree, goFile, domlsp.Range{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: semantic tokens range")
}
