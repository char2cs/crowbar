package prompt_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
	moved     usecase.MoveRequest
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

var errBusy = problem.New(problem.ChatBusy, "chat is busy")

type fakeRuns struct {
	sends     []usecase.SendRequest
	retracted [2]string
	answered  usecase.AnswerRequest
	waited    [2]string
	switched  usecase.SwitchRequest
	resumed   string
	compacted string
	stopped   string
	killed    string
	shell     [2]string
	err       error
}

func (f *fakeRuns) Send(
	_ context.Context,
	req usecase.SendRequest,
) (
	submission model.ThreadPromptSubmissionView,
	err error,
) {
	f.sends = append(f.sends, req)
	return model.ThreadPromptSubmissionView{RunnerID: "runner-1", TerminalSessionID: "term-1"}, f.err
}

func (f *fakeRuns) Retract(
	_ context.Context,
	id string,
	requestID string,
) (
	result model.ThreadRetractView,
	err error,
) {
	f.retracted = [2]string{id, requestID}
	return model.ThreadRetractView{State: "retracted", Text: "draft"}, f.err
}

func (f *fakeRuns) Answer(
	_ context.Context,
	req usecase.AnswerRequest,
) error {
	f.answered = req
	return f.err
}

func (f *fakeRuns) AnswerTerminalWait(
	_ context.Context,
	id string,
	answerID string,
) error {
	f.waited = [2]string{id, answerID}
	return f.err
}

func (f *fakeRuns) Resume(
	_ context.Context,
	id string,
) (
	runnerID string,
	err error,
) {
	f.resumed = id
	return "runner-2", f.err
}

func (f *fakeRuns) Switch(
	_ context.Context,
	req usecase.SwitchRequest,
) (
	runnerID string,
	err error,
) {
	f.switched = req
	return "runner-3", f.err
}

func (f *fakeRuns) Compact(
	_ context.Context,
	id string,
) error {
	f.compacted = id
	return f.err
}

func (f *fakeRuns) Stop(
	_ context.Context,
	id string,
) error {
	f.stopped = id
	return f.err
}

func (f *fakeRuns) Kill(
	_ context.Context,
	id string,
) error {
	f.killed = id
	return f.err
}

func (f *fakeRuns) StopShell(
	_ context.Context,
	id string,
	shellID string,
) error {
	f.shell = [2]string{id, shellID}
	return f.err
}

func newRunsEngine(
	t *testing.T,
	reads *fakeThreads,
	runs *fakeRuns,
	middleware ...gin.HandlerFunc,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(middleware...)
	prompt.Register(engine.Group("/v1"), usecase.Usecase{Reads: reads, Prompts: runs, Answers: runs})
	return engine
}

func TestPromptRoutesRefuseAThreadOfAnotherSpace(t *testing.T) {
	item := "/" + threadID
	tests := []struct {
		name string
		path string
		body string
	}{
		{"prompt", item + "/prompts", `{"text":"hi"}`},
		{"retract", item + "/prompts/r-1/retract", ""},
		{"choice", item + "/choices/c-1/answer", `{"optionIds":["a"]}`},
		{"terminal wait", item + "/terminal-wait/answer", `{"answerId":"a"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reads := newFake()
			reads.records[threadID] = model.ThreadView{ID: threadID, Space: "other"}
			runs := &fakeRuns{}

			rec := serve(t, newRunsEngine(t, reads, runs), http.MethodPost, tt.path, tt.body)

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.Equal(t, &fakeRuns{}, runs)
		})
	}
}
