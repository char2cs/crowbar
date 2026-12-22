package session

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestThreadRequest(t *testing.T) {
	tests := []struct {
		name   string
		thread Thread
		want   string
	}{
		{
			name:   "on the folder's worktree",
			thread: Thread{ID: "t1", Folder: "f1", Prompt: "hi"},
			want:   `{"id":"t1","folder":"f1","provider":"claude","prompt":"hi","footers":[{"ext":"git","submit":"git.new-thread","values":{"where":"this-worktree"}}]}`,
		},
		{
			name:   "with a new worktree",
			thread: Thread{ID: "t1", Folder: "f1", Branch: "b/1"},
			want:   `{"id":"t1","folder":"f1","provider":"claude","prompt":"","footers":[{"ext":"git","submit":"git.new-thread","values":{"where":"new-branch","name":"b/1"}}]}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request, err := tc.thread.Request("s1")
			require.NoError(t, err)
			require.Equal(t, http.MethodPost, request.Method)
			require.Equal(t, "/v1/spaces/s1/threads", request.Path)
			require.JSONEq(t, tc.want, string(request.Body))
		})
	}
}
