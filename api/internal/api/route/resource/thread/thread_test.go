package thread_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread"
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
	renamed   [3]string
	level     [2]string
	selected  [3]string
	moved     structure.MoveRequest
	cancelled [2]string
	deleted   string
	retried   string
	retryErr  error
	taken     []string
	surface   string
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

func (f *fakeThreads) Rename(
	_ context.Context,
	id string,
	title string,
	source string,
) error {
	f.renamed = [3]string{id, title, source}
	return f.mutateErr
}

func (f *fakeThreads) SetPermissionLevel(
	_ context.Context,
	id string,
	level string,
) error {
	f.level = [2]string{id, level}
	return f.mutateErr
}

func (f *fakeThreads) SetSelection(
	_ context.Context,
	id string,
	model string,
	effort string,
) error {
	f.selected = [3]string{id, model, effort}
	return f.mutateErr
}

func (f *fakeThreads) SwitchToTerminal(
	_ context.Context,
	_ string,
) (
	terminalSessionID string,
	err error,
) {
	f.surface = surfaceTerminal
	return "term-1", f.mutateErr
}

func (f *fakeThreads) SwitchToNative(
	_ context.Context,
	_ string,
) error {
	f.surface = surfaceChat
	return f.mutateErr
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
	thread.Register(engine.Group("/v1"), usecase.Usecase{
		Creation:  fake,
		Retries:   fake,
		Reads:     fake,
		Edits:     fake,
		Surface:   fake,
		Structure: fake,
	}, nil)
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

func TestRegisterMountsThreadRoutes(t *testing.T) {
	item := "/" + threadID
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"create", http.MethodPost, "", `{"id":"` + threadID + `"}`, http.StatusCreated},
		{"list", http.MethodGet, "", "", http.StatusOK},
		{"get", http.MethodGet, item, "", http.StatusOK},
		{"delete", http.MethodDelete, item, "", http.StatusOK},
		{"rename", http.MethodPost, item + "/rename", `{"title":"x"}`, http.StatusNoContent},
		{"selection", http.MethodPatch, item + "/selection", `{"model":"m"}`, http.StatusNoContent},
		{"permission level", http.MethodPut, item + "/permission-level", `{"level":"ask"}`, http.StatusOK},
		{"placement", http.MethodPatch, item + "/placement", `{"parentId":"f"}`, http.StatusOK},
		{"cancel move", http.MethodPost, item + "/move/cancel", "", http.StatusOK},
		{"switch to terminal", http.MethodPost, item + "/switch-to-terminal", "", http.StatusOK},
		{"switch to native", http.MethodPost, item + "/switch-to-native", "", http.StatusNoContent},
		{"retry", http.MethodPost, item + "/retry", "", http.StatusAccepted},
		{"branch out is absent", http.MethodPost, item + "/branch-out", "", http.StatusNotFound},
		{"workspaces is absent", http.MethodGet, "/workspaces", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, newFake()), tt.method, tt.path, tt.body)
			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
		})
	}
}

func TestThreadOfAnotherSpaceIsNotFound(t *testing.T) {
	fake := newFake()
	fake.records[threadID] = model.ThreadView{ID: threadID, Space: "other"}
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"delete", http.MethodDelete, "/" + threadID, ""},
		{"rename", http.MethodPost, "/" + threadID + "/rename", `{"title":"x"}`},
		{"selection", http.MethodPatch, "/" + threadID + "/selection", `{}`},
		{"permission level", http.MethodPut, "/" + threadID + "/permission-level", `{"level":"ask"}`},
		{"placement", http.MethodPatch, "/" + threadID + "/placement", `{}`},
		{"cancel move", http.MethodPost, "/" + threadID + "/move/cancel", ""},
		{"retry", http.MethodPost, "/" + threadID + "/retry", ""},
		{"switch to terminal", http.MethodPost, "/" + threadID + "/switch-to-terminal", ""},
		{"switch to native", http.MethodPost, "/" + threadID + "/switch-to-native", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, fake), tt.method, tt.path, tt.body)
			require.Equal(t, http.StatusNotFound, rec.Code)
			require.Empty(t, fake.deleted)
			require.Empty(t, fake.surface)
			require.Empty(t, fake.retried)
		})
	}
}
