package folder_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/folder"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	folderread "github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
)

type fakeEngine struct {
	snapshot  folderread.Snapshot
	created   writing.CreateInput
	creates   int
	renamed   []string
	moved     []arrangement.MoveInput
	deleted   []arrangement.DeleteInput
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
	snapshot folderread.Snapshot,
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
	f.deleted = append(f.deleted, in)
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
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	guarded := engine.Group("/v1")
	folder.Register(
		guarded,
		usecase.Usecase{Reader: fake, Writer: fake, Arranger: fake},
		fake,
	)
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
	req.Header.Set(idempotency.Header, "op")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRegisterMountsFolderRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{name: "tree is served", method: http.MethodGet, path: "/spaces/s1/tree", wantStatus: http.StatusOK},
		{name: "create is served", method: http.MethodPost, path: "/spaces/s1/folders", body: `{"name":"a"}`, wantStatus: http.StatusCreated},
		{name: "patch is served", method: http.MethodPatch, path: "/spaces/s1/folders/f1", body: `{"name":"b"}`, wantStatus: http.StatusOK},
		{name: "delete is served", method: http.MethodDelete, path: "/spaces/s1/folders/f1", wantStatus: http.StatusOK},
		{name: "retry is served", method: http.MethodPost, path: "/spaces/s1/folders/f1/retry", wantStatus: http.StatusOK},
		{name: "put is not served", method: http.MethodPut, path: "/spaces/s1/folders/f1", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, &fakeEngine{}), tt.method, tt.path, tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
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
