package folder_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDeleteAnswers(t *testing.T) {
	tests := []struct {
		name       string
		fake       *fakeEngine
		wantStatus int
		wantBody   string
	}{
		{name: "user folder is deleted", fake: &fakeEngine{}, wantStatus: http.StatusOK, wantBody: `"id":"f1"`},
		{name: "owned folder is refused with the generic code", fake: &fakeEngine{deleteErr: structure.ErrOwnedFolder}, wantStatus: http.StatusForbidden, wantBody: "only the owner removes an owned folder"},
		{name: "working thread inside is refused", fake: &fakeEngine{deleteErr: problem.New(problem.TreeSubtreeWorking, "A chat in here is still working; stop it first")}, wantStatus: http.StatusConflict, wantBody: "tree_subtree_working"},
		{name: "unknown folder is not found", fake: &fakeEngine{deleteErr: problem.ErrNotFound}, wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodDelete, "/spaces/s1/folders/f1", "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []arrangement.DeleteInput{{Space: "s1", ID: "f1", Operation: "op"}}, tt.fake.deleted)
		})
	}
}
