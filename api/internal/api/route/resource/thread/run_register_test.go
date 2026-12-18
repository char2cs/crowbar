package thread_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/answer"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/prompt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errBusy = problem.New(problem.ChatBusy, "chat is busy")

type fakeRuns struct {
	sends     []threadprompt.SendRequest
	retracted [2]string
	answered  answer.AnswerRequest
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
	req threadprompt.SendRequest,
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
	req answer.AnswerRequest,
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
	thread.Register(engine.Group("/v1"), usecase.Usecase{
		Reads:    reads,
		Prompts:  runs,
		Answers:  runs,
		Halts:    runs,
		Sessions: runs,
	}, nil)
	return engine
}

func TestRunRoutesRefuseAThreadOfAnotherSpace(t *testing.T) {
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
		{"switch", item + "/switch", `{}`},
		{"resume", item + "/resume", ""},
		{"compact", item + "/compact", ""},
		{"stop shell", item + "/shells/s-1/stop", ""},
		{"stop", item + "/stop", ""},
		{"kill", item + "/kill", ""},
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
