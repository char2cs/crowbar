package folderview_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
)

func TestOptionsViewOf_SendsOnlyWhatIsSet(t *testing.T) {
	tests := []struct {
		name    string
		options option.Set
		want    string
	}{
		{"none", option.Set{}, `{}`},
		{"newest first", option.Set{NewestFirst: true}, `{"newestFirst":true}`},
		{"folded", option.Set{Folded: true}, `{"folded":true}`},
		{"fixed", option.Set{Fixed: true}, `{"fixed":true}`},
		{"waiting", option.Set{Attention: option.AttentionWaiting}, `{"attention":"waiting"}`},
		{"failed", option.Set{Attention: option.AttentionFailed}, `{"attention":"failed"}`},
		{
			"a flow",
			option.Set{Flow: threadflow.Ref{Extension: "flow", ID: "change"}},
			`{"flow":{"ext":"flow","id":"change"}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(folderview.OptionsViewOf(tc.options))

			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(raw))
		})
	}
}
