package lifecycle_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

const (
	surfaceTerminal = "terminal"
	surfaceChat     = "chat"
	spaceID         = "space-1"
	threadID        = "4f1c2c0e-6b1f-4a8e-9d5f-0c1f7a1b2c3d"
)

var errEngine = errors.New("engine failed")

type fakeThreads struct {
	created   map[string]model.ThreadView
	creates   int
	records   map[string]model.ThreadView
	snapshots map[string]model.ThreadView
	moved     structure.MoveRequest
	cancelled [2]string
	deleted   string
	retried   string
	retryErr  error
	taken     []string
	err       error
	mutateErr error
}

func newFake() *fakeThreads {
	view := model.ThreadView{ID: threadID, Space: spaceID, Title: "Fix"}
	return &fakeThreads{
		created:   map[string]model.ThreadView{},
		records:   map[string]model.ThreadView{threadID: view},
		snapshots: map[string]model.ThreadView{threadID: view},
	}
}

func (f *fakeThreads) Create(
	_ context.Context,
	req creation.CreateRequest,
) (
	view model.ThreadView,
	err error,
) {
	if f.err != nil {
		return model.ThreadView{}, f.err
	}
	if existing, ok := f.created[req.ID]; ok {
		return existing, nil
	}
	f.creates++
	view = model.ThreadView{ID: req.ID, Space: req.Space, Surface: req.Surface}
	f.created[req.ID] = view
	return view, nil
}

func (f *fakeThreads) Retry(
	_ context.Context,
	id string,
) error {
	f.retried = id
	return f.retryErr
}

func (f *fakeThreads) Get(
	_ context.Context,
	id string,
) (
	view model.ThreadView,
	err error,
) {
	if f.err != nil {
		return model.ThreadView{}, f.err
	}
	return f.records[id], nil
}

func (f *fakeThreads) List(
	_ context.Context,
	_ string,
) (
	views []model.ThreadView,
	err error,
) {
	if f.err != nil {
		return nil, f.err
	}
	for _, record := range f.records {
		views = append(views, record)
	}
	return views, nil
}

func (f *fakeThreads) Snapshot(
	_ context.Context,
	id string,
) (
	snapshot model.ThreadView,
	err error,
) {
	if f.err != nil {
		return model.ThreadView{}, f.err
	}
	return f.snapshots[id], nil
}

func (f *fakeThreads) Move(
	_ context.Context,
	req structure.MoveRequest,
) error {
	f.moved = req
	return f.mutateErr
}

func (f *fakeThreads) CancelMove(
	_ context.Context,
	id string,
	reason string,
) error {
	f.cancelled = [2]string{id, reason}
	return f.mutateErr
}

func (f *fakeThreads) Delete(
	_ context.Context,
	id string,
) (
	taken []string,
	err error,
) {
	f.deleted = id
	return f.taken, f.mutateErr
}

func newEngine(
	t *testing.T,
	fake *fakeThreads,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	lifecycle.Register(engine.Group("/v1"), usecase.Usecase{Creation: fake, Retries: fake, Reads: fake, Structure: fake})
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
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1/spaces/"+spaceID+"/threads"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}
