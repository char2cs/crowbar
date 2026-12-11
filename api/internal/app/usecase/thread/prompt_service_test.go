package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestPrompts(t *testing.T) {
	t.Parallel()

	send := func(req thread.SendRequest) func(thread.Usecase) error {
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
	runErrCases(t, []errCase{
		{
			name:  "send",
			run:   send(thread.SendRequest{Thread: "t1", Text: "hi", RequestID: "r1", Provider: "claude"}),
			calls: []string{"send t1 hi r1 claude"},
		},
		{name: "send without thread", run: send(thread.SendRequest{Text: "hi"}), fail: thread.ErrThreadRequired},
		{name: "retract", run: retract("t1"), calls: []string{"retract t1 r1"}},
		{name: "retract without thread", run: retract(""), fail: thread.ErrThreadRequired},
	})
}

func TestSendCarriesTheRetriedRequest(t *testing.T) {
	t.Parallel()

	fake := &fakeAgent{runner: "runner"}
	usecase := newUsecase(fake, &fakeFiles{})

	submission, err := usecase.Prompts.Send(t.Context(), thread.SendRequest{Thread: "t1", RetryOf: "r0"})

	require.NoError(t, err)
	assert.Equal(t, "runner", submission.RunnerID)
	assert.Equal(t, "r0", fake.retryOf)
}
