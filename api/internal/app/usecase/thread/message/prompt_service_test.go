package message_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPrompts(t *testing.T) {
	t.Parallel()

	send := func(req message.SendRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Prompts.Send(t.Context(), req)
			return err
		}
	}
	retract := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Prompts.Retract(t.Context(), id, "r1")
			return err
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{
			Name:  "send",
			Run:   send(message.SendRequest{Thread: "t1", Text: "hi", RequestID: "r1", Provider: "claude"}),
			Calls: []string{"send t1 hi r1 claude"},
		},
		{Name: "send without thread", Run: send(message.SendRequest{Text: "hi"}), Fail: threadargument.ErrThreadRequired},
		{Name: "retract", Run: retract("t1"), Calls: []string{"retract t1 r1"}},
		{Name: "retract without thread", Run: retract(""), Fail: threadargument.ErrThreadRequired},
	})
}

func TestSendCarriesTheRetriedRequest(t *testing.T) {
	t.Parallel()

	fake := &spy.Agent{Runner: "runner"}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	submission, err := usecase.Prompts.Send(t.Context(), message.SendRequest{Thread: "t1", RetryOf: "r0"})

	require.NoError(t, err)
	assert.Equal(t, "runner", submission.RunnerID)
	assert.Equal(t, "r0", fake.RetryOf)
}

func TestSendMapsSelectionAndSubmission(t *testing.T) {
	t.Parallel()

	fake := &spy.Agent{Runner: "runner", Terminal: "term1"}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	submission, err := usecase.Prompts.Send(t.Context(), message.SendRequest{
		Thread:    "t1",
		Selection: &message.SendSelection{Model: "opus", Effort: "high"},
	})

	require.NoError(t, err)
	assert.Equal(t, model.ThreadPromptSubmissionView{RunnerID: "runner", TerminalSessionID: "term1"}, submission)
	assert.Equal(t, &agent.ChatSelection{Model: "opus", Effort: "high"}, fake.Selection)
}

func TestSendWithoutSelectionPassesNone(t *testing.T) {
	t.Parallel()

	fake := &spy.Agent{}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	_, err := usecase.Prompts.Send(t.Context(), message.SendRequest{Thread: "t1"})

	require.NoError(t, err)
	assert.Nil(t, fake.Selection)
}

func TestRetractReturnsTheView(t *testing.T) {
	t.Parallel()

	fake := &spy.Agent{Retracted: agent.RetractResult{State: "retracted", Text: "hi"}}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	result, err := usecase.Prompts.Retract(t.Context(), "t1", "r1")

	require.NoError(t, err)
	assert.Equal(t, model.ThreadRetractView{State: "retracted", Text: "hi"}, result)
}
