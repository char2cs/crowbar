package folder_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestTreeAnswers(t *testing.T) {
	snapshot := usecase.Snapshot{
		Rev:     7,
		Offsets: structure.ReadOffsets{Folders: 41, Threads: 42},
		Tree: model.TreeView{
			Space: "s1",
			Folders: []model.FolderView{
				{ID: "repo", Space: "s1", Owner: "git", Enabled: true, State: model.FolderStateView{Kind: "ready"}},
			},
			Threads: []model.TreeThreadView{{Thread: "t1", Folder: "repo"}},
		},
	}
	tests := []struct {
		name       string
		fake       *fakeEngine
		wantStatus int
		wantBody   []string
	}{
		{
			name:       "snapshot carries folders, threads, owner, state and the stream cursor",
			fake:       &fakeEngine{snapshot: snapshot},
			wantStatus: http.StatusOK,
			wantBody:   []string{`"spaceId":"s1"`, `"owner":"git"`, `"kind":"ready"`, `"thread":"t1"`, `"rev":7`, `"offsets":{"folders":41,"threads":42}`},
		},
		{
			name:       "unknown Space is not found",
			fake:       &fakeEngine{treeErr: problem.ErrNotFound},
			wantStatus: http.StatusNotFound,
			wantBody:   []string{"not found"},
		},
		{
			name:       "engine failure is reported",
			fake:       &fakeEngine{treeErr: errors.New("engine failed")},
			wantStatus: http.StatusInternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodGet, "/spaces/s1/tree", "")
			require.Equal(t, tt.wantStatus, rec.Code)
			requireContainsAll(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestTreeReadsOncePerRequest(t *testing.T) {
	fake := &fakeEngine{}

	rec := serve(t, newEngine(t, fake), http.MethodGet, "/spaces/s1/tree", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 1, fake.treeReads)
}

func requireContainsAll(
	t *testing.T,
	body string,
	wants []string,
) {
	t.Helper()
	for _, want := range wants {
		require.Contains(t, body, want)
	}
}
