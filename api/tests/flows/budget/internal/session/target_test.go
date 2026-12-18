package session

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	spaceCreated = `{"data":{"id":"s1"}}`
	treeWithGit  = `{"data":{"folders":[{"id":"f0","owner":"user"},{"id":"f1","owner":"git"}]}}`
	treeNoGit    = `{"data":{"folders":[{"id":"f0","owner":"user"}]}}`
)

func spaceServer(
	tree string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.Method == http.MethodPost {
			_, _ = w.Write([]byte(spaceCreated))
			return
		}
		_, _ = w.Write([]byte(tree))
	}
}

func TestCreateTarget(t *testing.T) {
	tests := []struct {
		name    string
		tree    string
		want    Target
		wantErr error
	}{
		{name: "finds the git folder", tree: treeWithGit, want: Target{space: "s1", folder: "f1"}},
		{name: "no git folder", tree: treeNoGit, wantErr: ErrNoGitFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			open := sessionOn(t, spaceServer(tc.tree))
			got, err := CreateTarget(context.Background(), open, "/repo")
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestTargetFooterRequest(t *testing.T) {
	request := Target{space: "s1", folder: "f1"}.FooterRequest()
	require.Equal(t, http.MethodGet, request.Method)
	require.Equal(t, "/v1/slots/new-thread.footer", request.Path)
	require.Equal(t, "f1", request.Query.Get("folder"))
	require.Equal(t, "s1", request.Query.Get("space"))
	require.Equal(t, "new", request.Query.Get("mode"))
}
