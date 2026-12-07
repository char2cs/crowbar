package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestSearchRequestViewDecodes(t *testing.T) {
	tests := []struct {
		name string
		body string
		want model.SearchRequestView
	}{
		{
			"all fields",
			`{"query":"needle","caseSensitive":true,"wholeWord":true,"regex":true,"include":["*.go"],"exclude":["vendor"]}`,
			model.SearchRequestView{Query: "needle", CaseSensitive: true, WholeWord: true, Regex: true, Include: []string{"*.go"}, Exclude: []string{"vendor"}},
		},
		{"only query", `{"query":"x"}`, model.SearchRequestView{Query: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got model.SearchRequestView

			require.NoError(t, json.Unmarshal([]byte(tc.body), &got))
			assert.Equal(t, tc.want, got)
		})
	}
}
