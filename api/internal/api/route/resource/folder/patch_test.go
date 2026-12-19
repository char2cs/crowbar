package folder_test

import (
	"math"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrange"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/read"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func placed() read.Snapshot {
	return read.Snapshot{Tree: model.TreeView{Folders: []model.FolderView{{ID: "f1", Parent: "home"}}}}
}

func TestPatchAnswers(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		fake       *fakeEngine
		wantStatus int
		wantBody   string
		wantRename []string
		wantMoves  []arrange.MoveInput
	}{
		{
			name:       "rename only",
			body:       `{"name":"Docs"}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusOK,
			wantBody:   `"id":"f1"`,
			wantRename: []string{"s1/f1/Docs"},
		},
		{
			name:       "move to a parent at an order",
			body:       `{"parentId":"other","order":3}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusOK,
			wantMoves:  []arrange.MoveInput{{Space: "s1", ID: "f1", Parent: "other", Index: 3}},
		},
		{
			name:       "move to Space level appends",
			body:       `{"parentId":""}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusOK,
			wantMoves:  []arrange.MoveInput{{Space: "s1", ID: "f1", Index: math.MaxInt32}},
		},
		{
			name:       "reorder keeps the current parent",
			body:       `{"order":0}`,
			fake:       &fakeEngine{snapshot: placed()},
			wantStatus: http.StatusOK,
			wantMoves:  []arrange.MoveInput{{Space: "s1", ID: "f1", Parent: "home", Index: 0}},
		},
		{
			name:       "rename and move together",
			body:       `{"name":"Docs","parentId":"other","order":1}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusOK,
			wantRename: []string{"s1/f1/Docs"},
			wantMoves:  []arrange.MoveInput{{Space: "s1", ID: "f1", Parent: "other", Index: 1}},
		},
		{
			name:       "reorder of an unknown folder is not found",
			body:       `{"order":0}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "empty patch is refused",
			body:       `{}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "malformed body is refused",
			body:       `{`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "refused rename moves nothing",
			body:       `{"name":"Docs","parentId":"other"}`,
			fake:       &fakeEngine{renameErr: problem.New(problem.Forbidden, "only its owner changes this row")},
			wantStatus: http.StatusForbidden,
			wantBody:   "only its owner changes this row",
			wantRename: []string{"s1/f1/Docs"},
		},
		{
			name:       "refused drag surfaces the reason",
			body:       `{"parentId":"other","order":0}`,
			fake:       &fakeEngine{moveErr: problem.New(problem.TreeCrossContext, "git: Read-only: this branch is locked")},
			wantStatus: http.StatusConflict,
			wantBody:   "git: Read-only: this branch is locked",
			wantMoves:  []arrange.MoveInput{{Space: "s1", ID: "f1", Parent: "other", Index: 0}},
		},
		{
			name:       "tree read failure on reorder is reported",
			body:       `{"order":0}`,
			fake:       &fakeEngine{treeErr: problem.ErrUnavailable},
			wantStatus: http.StatusServiceUnavailable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodPatch, "/spaces/s1/folders/f1", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantRename, tt.fake.renamed)
			require.Equal(t, tt.wantMoves, tt.fake.moved)
		})
	}
}
