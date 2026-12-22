package session

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	spaceCreated = `{"data":{"id":"s1"}}`
	treeWithGit  = `{"data":{"folders":[{"id":"f0","owner":"user"},{"id":"f2","owner":"git","parentId":"f1"},{"id":"f1","owner":"git"}]}}`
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
		{name: "finds the repository folder", tree: treeWithGit, want: Target{Space: "s1", Folder: "f1", Repository: "/repo"}},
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

func TestCreateTargetAsksGitToAddTheRepository(t *testing.T) {
	var actions []string
	var failures []error
	open := sessionOn(t, func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == gitActionPath {
			body, err := io.ReadAll(r.Body)
			failures = append(failures, err)
			actions = append(actions, string(body))
		}
		spaceServer(treeWithGit)(w, r)
	})
	_, err := CreateTarget(context.Background(), open, "/repo")
	require.NoError(t, err)
	require.NoError(t, errors.Join(failures...))
	require.Len(t, actions, 1)
	require.JSONEq(t, `{"id":"git.add-repo","origin":"user","spaceId":"s1","values":{"name":"budget","path":"/repo"}}`, actions[0])
}

func TestTargetFooterRequest(t *testing.T) {
	request := Target{Space: "s1", Folder: "f1"}.FooterRequest()
	require.Equal(t, http.MethodGet, request.Method)
	require.Equal(t, "/v1/slots/new-thread.footer", request.Path)
	require.Equal(t, "f1", request.Query.Get("folder"))
	require.Equal(t, "s1", request.Query.Get("space"))
	require.Equal(t, "new", request.Query.Get("mode"))
}
