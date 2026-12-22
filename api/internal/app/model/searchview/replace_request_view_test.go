package searchview_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/searchview"
)

func TestReplaceRequestViewDecodes(t *testing.T) {
	tests := []struct {
		name string
		body string
		want searchview.ReplaceRequestView
	}{
		{
			"all fields",
			`{"query":"needle","replacement":"pin","scope":"file:a.go","caseSensitive":true,"wholeWord":true,"regex":true}`,
			searchview.ReplaceRequestView{Query: "needle", Replacement: "pin", Scope: "file:a.go", CaseSensitive: true, WholeWord: true, Regex: true},
		},
		{"only query", `{"query":"x"}`, searchview.ReplaceRequestView{Query: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got searchview.ReplaceRequestView

			require.NoError(t, json.Unmarshal([]byte(tc.body), &got))
			assert.Equal(t, tc.want, got)
		})
	}
}
