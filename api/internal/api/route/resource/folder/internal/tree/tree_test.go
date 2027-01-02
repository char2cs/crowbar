package tree_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/folder/internal/tree"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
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

func (f *fakeEngine) Reorder(
	context.Context,
	arrangement.ReorderInput,
) error {
	return f.moveErr
}

func (f *fakeEngine) Delete(
	_ context.Context,
	space string,
	id string,
) error {
	f.deleted = append(f.deleted, space+"/"+id)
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
	tree.Register(guarded, usecase.Usecase{Reader: fake, Writer: fake, Arranger: fake})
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

func TestTreeAnswers(t *testing.T) {
	snapshot := domainread.Snapshot{
		Rev:     7,
		Offsets: structure.ReadOffsets{Folders: 41, Threads: 42},
		Tree: spaceview.Tree{
			Space: "s1",
			Folders: []folderview.View{
				{ID: "repo", Space: "s1", Owner: "git", Enabled: true, State: folderview.StateView{Kind: "ready"}},
			},
			Threads: []folderview.ThreadView{{Thread: "t1", Folder: "repo"}},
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
