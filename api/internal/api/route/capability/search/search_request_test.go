package search_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

func TestSearchRequestBinding(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		body string
		want workbench.SearchRequest
	}{
		{
			name: "query only",
			body: `{"query":"fmt"}`,
			want: workbench.SearchRequest{Query: "fmt"},
		},
		{
			name: "every option",
			body: `{"query":"fmt","caseSensitive":true,"wholeWord":true,"regex":true,"include":["*.go"],"exclude":["vendor/**"]}`,
			want: workbench.SearchRequest{
				Query:         "fmt",
				CaseSensitive: true,
				WholeWord:     true,
				Regex:         true,
				Include:       []string{"*.go"},
				Exclude:       []string{"vendor/**"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			access := &fakeAccess{}
			rec := send(newRouter(access), http.MethodPost, threadURL+"/search", tc.body)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, tc.want, access.searchReq)
		})
	}
}
