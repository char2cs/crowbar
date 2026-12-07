package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestSearchResultViewEncodes(t *testing.T) {
	tests := []struct {
		name string
		view model.SearchResultView
		want string
	}{
		{
			"match",
			model.SearchResultView{
				Results: []model.SearchHitView{
					{FilePath: "a.go", LineNumber: 3, LineText: "needle", MatchStart: 0, MatchEnd: 6},
				},
			},
			`{"results":[{"filePath":"a.go","lineNumber":3,"lineText":"needle","matchStart":0,"matchEnd":6}],"truncated":false}`,
		},
		{
			"truncated",
			model.SearchResultView{Results: []model.SearchHitView{}, Truncated: true},
			`{"results":[],"truncated":true}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.view)

			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}
