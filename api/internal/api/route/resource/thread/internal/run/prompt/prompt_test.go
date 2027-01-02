package prompt_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/run/prompt"
	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	domainprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	domainanswer "github.com/char2cs/crowbar/api/internal/app/usecase/thread/reply"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	surfaceTerminal = "terminal"
	surfaceChat     = "chat"
	spaceID         = "space-1"
	threadID        = "4f1c2c0e-6b1f-4a8e-9d5f-0c1f7a1b2c3d"
)

type fakeThreads struct {
	created   map[string]threadview.View
	records   map[string]threadview.View
	snapshots map[string]threadview.View
	err       error
}

func newFake() *fakeThreads {
	view := threadview.View{ID: threadID, Space: spaceID, Title: "Fix"}
	return &fakeThreads{
		created:   map[string]threadview.View{},
		records:   map[string]threadview.View{threadID: view},
		snapshots: map[string]threadview.View{threadID: view},
	}
}

func (f *fakeThreads) Get(
	_ context.Context,
	id string,
) (
	view threadview.View,
	err error,
) {
	if f.err != nil {
		return threadview.View{}, f.err
	}
	return f.records[id], nil
}

func (f *fakeThreads) List(
	_ context.Context,
	_ string,
) (
	views []threadview.View,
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
	snapshot threadview.View,
	err error,
) {
	if f.err != nil {
		return threadview.View{}, f.err
	}
	return f.snapshots[id], nil
}

func serve(
	t *testing.T,
	engine *gin.Engine,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/spaces/"+spaceID+"/threads"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

var errBusy = problem.New(problem.ChatBusy, "chat is busy")

type fakeRuns struct {
	domainprompt.Prompts

	sends     []domainprompt.SendRequest
	released  string
	retracted [3]string
	unqueued  [3]string
	answered  domainanswer.AnswerRequest
	waited    [2]string
	switched  session.SwitchRequest
	resumed   string
	compacted string
	stopped   string
	killed    string
	shell     [2]string
	err       error
}

func (f *fakeRuns) Send(
	_ context.Context,
	req domainprompt.SendRequest,
) (
	submission promptview.SubmissionView,
	err error,
) {
	f.sends = append(f.sends, req)
	return promptview.SubmissionView{RunnerID: "runner-1", TerminalSessionID: "term-1"}, f.err
}

func (f *fakeRuns) SendQueued(
	_ context.Context,
	id string,
) error {
	f.released = id
	return f.err
}

func (f *fakeRuns) Retract(
	_ context.Context,
	id string,
	requestID string,
	takeBack string,
) (
	result promptview.RetractView,
	err error,
) {
	f.retracted = [3]string{id, requestID, takeBack}
	return promptview.RetractView{State: "retracted", Text: "draft"}, f.err
}

func (f *fakeRuns) Unqueue(
	_ context.Context,
	id string,
	requestID string,
	takeBack string,
) (
	result promptview.RetractView,
	err error,
) {
	f.unqueued = [3]string{id, requestID, takeBack}
	return promptview.RetractView{State: "retracted", Text: "draft"}, f.err
}

func (f *fakeRuns) Answer(
	_ context.Context,
	req domainanswer.AnswerRequest,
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
	req session.SwitchRequest,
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
			reads.records[threadID] = threadview.View{ID: threadID, Space: "other"}
			runs := &fakeRuns{}

			rec := serve(t, newRunsEngine(t, reads, runs), tt.path, tt.body)

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.Equal(t, &fakeRuns{}, runs)
		})
	}
}
