package search_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

func TestReplaceRequestBinding(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		body string
		want workbench.ReplaceRequest
	}{
		{
			name: "query and replacement",
			body: `{"query":"fmt","replacement":"log"}`,
			want: workbench.ReplaceRequest{Query: "fmt", Replacement: "log"},
		},
		{
			name: "every option",
			body: `{"query":"fmt","replacement":"log","scope":"file:a.go","caseSensitive":true,"wholeWord":true,"regex":true}`,
			want: workbench.ReplaceRequest{
				Query:         "fmt",
				Replacement:   "log",
				Scope:         "file:a.go",
				CaseSensitive: true,
				WholeWord:     true,
				Regex:         true,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			access := &fakeAccess{}
			rec := send(newRouter(access), http.MethodPost, threadURL+"/search/replace", tc.body)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, tc.want, access.replaceReq)
		})
	}
}
