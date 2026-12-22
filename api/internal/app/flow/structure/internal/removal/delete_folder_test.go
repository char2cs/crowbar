package removal_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDeleteFolder(t *testing.T) {
	idle := map[string]string{"a": "ready", "b": "ready", "c": "ready"}
	tests := []deleteCase{
		{name: "idle subtree deletes the folder", target: "home", states: idle, wantFolders: []string{"home"}},
		{name: "owned folder is never deleted", target: "repo", states: map[string]string{"d": "pending"}, wantErr: removal.ErrOwnedFolder},
		{name: "threads already deleted do not block the folder", target: "home", stateErr: problem.ErrNotFound, wantFolders: []string{"home"}},
		{name: "tree read failure", target: "home", foldersErr: errBoom, wantErr: errBoom},
		{name: "thread delete failure", target: "home", states: map[string]string{"a": "pending"}, threadErr: errBoom, wantErr: errBoom, wantThreads: []string{"a"}},
		{name: "folder delete failure", target: "home", states: idle, deleteErr: errBoom, wantErr: errBoom, wantFolders: []string{"home"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runDeleteCase(t, tt) })
	}
}
