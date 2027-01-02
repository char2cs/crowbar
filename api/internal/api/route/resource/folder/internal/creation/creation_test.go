package creation_test

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/folder/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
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
	creation.Register(guarded, usecase.Usecase{Reader: fake, Writer: fake, Arranger: fake})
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

type memoryStore struct {
	mu      sync.Mutex
	results map[string][]byte
}

func (m *memoryStore) Reserve(
	_ context.Context,
	client string,
	key string,
) (
	idempotency.Outcome,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	stored, seen := m.results[client+key]
	if !seen {
		m.results[client+key] = nil
		return idempotency.Outcome{State: idempotency.Reserved}, nil
	}
	if stored == nil {
		return idempotency.Outcome{State: idempotency.Pending}, nil
	}
	return idempotency.Outcome{State: idempotency.Completed, Result: stored}, nil
}

func (m *memoryStore) Complete(
	_ context.Context,
	client string,
	key string,
	result []byte,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.results[client+key] = result
	return nil
}

func TestCreateAnswers(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		fake       *fakeEngine
		wantStatus int
		wantBody   string
		wantInput  writing.CreateInput
	}{
		{
			name:       "create appends to the named parent",
			body:       `{"name":"Docs","parentId":"home"}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusCreated,
			wantBody:   `"id":"made"`,
			wantInput:  writing.CreateInput{Space: "s1", Parent: "home", Label: "Docs", Index: math.MaxInt32},
		},
		{
			name:       "create honours the minted id and order",
			body:       `{"id":"f9","name":"Docs","order":2}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusCreated,
			wantInput:  writing.CreateInput{Space: "s1", ID: "f9", Label: "Docs", Index: 2},
		},
		{
			name:       "malformed body is refused",
			body:       `{`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "refusal surfaces its problem code",
			body:       `{"name":"Docs"}`,
			fake:       &fakeEngine{createErr: problem.New(problem.TreeNotAContainer, "That row can't hold this one")},
			wantStatus: http.StatusConflict,
			wantBody:   "tree_not_a_container",
			wantInput:  writing.CreateInput{Space: "s1", Label: "Docs", Index: math.MaxInt32},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodPost, "/spaces/s1/folders", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantInput, tt.fake.created)
		})
	}
}

func TestCreateRunsOnceUnderARepeatedIdempotencyKey(t *testing.T) {
	fake := &fakeEngine{}
	guard := idempotency.New(&memoryStore{results: map[string][]byte{}}, localClient)
	engine := newEngine(t, fake, guard.Handler())

	first := sendKeyed(t, engine)
	second := sendKeyed(t, engine)

	require.Equal(t, http.StatusCreated, first.Code)
	require.Equal(t, first.Code, second.Code)
	require.JSONEq(t, first.Body.String(), second.Body.String())
	require.Equal(t, 1, fake.creates)
}

func localClient(
	_ context.Context,
) (
	client string,
	ok bool,
) {
	return "client-1", true
}

func sendKeyed(
	t *testing.T,
	engine *gin.Engine,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/spaces/s1/folders", strings.NewReader(`{"name":"Docs"}`))
	req.Header.Set(idempotency.Header, "key-1")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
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
