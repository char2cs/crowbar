package editing_test

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/folder/internal/editing"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	domainread "github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeEngine struct {
	snapshot  domainread.Snapshot
	created   writing.CreateInput
	creates   int
	renamed   []string
	moved     []arrangement.MoveInput
	deleted   []string
	retried   []string
	treeErr   error
	treeReads int
	createErr error
	renameErr error
	moveErr   error
	deleteErr error
	retryErr  error
	image     []byte
	iconErr   error
	iconFor   string
}

func (f *fakeEngine) Icon(
	_ context.Context,
	space string,
	id string,
) (
	image []byte,
	err error,
) {
	f.iconFor = space + "/" + id
	return f.image, f.iconErr
}

func (f *fakeEngine) countRead() (
	read struct{},
	err error,
) {
	f.treeReads++
	return read, nil
}

func (f *fakeEngine) Tree(
	ctx context.Context,
	space string,
) (
	snapshot domainread.Snapshot,
	err error,
) {
	for range 2 {
		_, _ = readonce.Do(ctx, "tree", f.countRead)
	}
	return f.snapshot, f.treeErr
}

func (f *fakeEngine) Create(
	_ context.Context,
	in writing.CreateInput,
) (
	created folderview.View,
	err error,
) {
	f.creates++
	f.created = in
	return folderview.View{ID: "made", Space: in.Space, Parent: in.Parent}, f.createErr
}

func (f *fakeEngine) Rename(
	_ context.Context,
	space string,
	id string,
	label string,
) error {
	f.renamed = append(f.renamed, space+"/"+id+"/"+label)
	return f.renameErr
}

func (f *fakeEngine) Move(
	_ context.Context,
	in arrangement.MoveInput,
) error {
	f.moved = append(f.moved, in)
	return f.moveErr
}

func (f *fakeEngine) Delete(
	_ context.Context,
	in arrangement.DeleteInput,
) error {
	f.deleted = append(f.deleted, in.Space+"/"+in.ID)
	return f.deleteErr
}

func (f *fakeEngine) Retry(
	_ context.Context,
	space string,
	folderID string,
) error {
	f.retried = append(f.retried, space+"/"+folderID)
	return f.retryErr
}

func newEngine(
	t *testing.T,
	fake *fakeEngine,
	middleware ...gin.HandlerFunc,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	guarded := engine.Group("/v1", middleware...)
	editing.Register(guarded, usecase.Usecase{Reader: fake, Writer: fake, Arranger: fake})
	return engine
}

func serve(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func placed() domainread.Snapshot {
	return domainread.Snapshot{Tree: spaceview.Tree{Folders: []folderview.View{{ID: "f1", Parent: "home"}}}}
}

func TestPatchAnswers(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		fake       *fakeEngine
		wantStatus int
		wantBody   string
		wantRename []string
		wantMoves  []arrangement.MoveInput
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
			wantMoves:  []arrangement.MoveInput{{Space: "s1", ID: "f1", Parent: "other", Index: 3}},
		},
		{
			name:       "move to Space level appends",
			body:       `{"parentId":""}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusOK,
			wantMoves:  []arrangement.MoveInput{{Space: "s1", ID: "f1", Index: math.MaxInt32}},
		},
		{
			name:       "reorder keeps the current parent",
			body:       `{"order":0}`,
			fake:       &fakeEngine{snapshot: placed()},
			wantStatus: http.StatusOK,
			wantMoves:  []arrangement.MoveInput{{Space: "s1", ID: "f1", Parent: "home", Index: 0}},
		},
		{
			name:       "rename and move together",
			body:       `{"name":"Docs","parentId":"other","order":1}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusOK,
			wantRename: []string{"s1/f1/Docs"},
			wantMoves:  []arrangement.MoveInput{{Space: "s1", ID: "f1", Parent: "other", Index: 1}},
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
			wantMoves:  []arrangement.MoveInput{{Space: "s1", ID: "f1", Parent: "other", Index: 0}},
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

func (f *fakeEngine) ShownFolder(
	context.Context,
	string,
	string,
) (
	folderview.View,
	bool,
	error,
) {
	return folderview.View{}, false, nil
}

func (f *fakeEngine) ShownThread(
	context.Context,
	string,
	string,
) (
	folderview.ThreadView,
	bool,
	error,
) {
	return folderview.ThreadView{}, false, nil
}
