package message_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPrompts(t *testing.T) {
	t.Parallel()

	send := func(req message.SendRequest) func(message.Prompts) error {
		return func(usecase message.Prompts) error {
			_, err := usecase.Send(t.Context(), req)
			return err
		}
	}
	retract := func(id string) func(message.Prompts) error {
		return func(usecase message.Prompts) error {
			_, err := usecase.Retract(t.Context(), id, "r1", "tb")
			return err
		}
	}
	unqueue := func(id string) func(message.Prompts) error {
		return func(usecase message.Prompts) error {
			_, err := usecase.Unqueue(t.Context(), id, "r1", "tb")
			return err
		}
	}
	outcomes := func(id string) func(message.Prompts) error {
		return func(usecase message.Prompts) error {
			_, err := usecase.Outcomes(t.Context(), id, []string{"r1", "r2"})
			return err
		}
	}
	runErrCases(t, []errCase{
		{Name: "outcomes", Run: outcomes("t1"), Calls: []string{"outcomes t1 [r1 r2]"}},
		{Name: "outcomes without thread", Run: outcomes(""), Fail: threadargument.ErrThreadRequired},
		{
			Name:  "send",
			Run:   send(message.SendRequest{Thread: "t1", Text: "hi", RequestID: "r1", Provider: "claude"}),
			Calls: []string{"send t1 hi r1 claude"},
		},
		{Name: "send without thread", Run: send(message.SendRequest{Text: "hi"}), Fail: threadargument.ErrThreadRequired},
		{Name: "retract", Run: retract("t1"), Calls: []string{"retract t1 r1 tb"}},
		{Name: "unqueue", Run: unqueue("t1"), Calls: []string{"unqueue t1 r1 tb"}},
		{Name: "send queued", Run: sendQueued("t1"), Calls: []string{"release t1"}},
		{Name: "send queued without thread", Run: sendQueued(""), Fail: threadargument.ErrThreadRequired},
		{Name: "retract without thread", Run: retract(""), Fail: threadargument.ErrThreadRequired},
		{Name: "unqueue without thread", Run: unqueue(""), Fail: threadargument.ErrThreadRequired},
	})
}

func TestSendCarriesTheRetriedRequest(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{Runner: "runner"}
	usecase := newService(fake)

	submission, err := usecase.Send(t.Context(), message.SendRequest{Thread: "t1", RetryOf: "r0"})

	require.NoError(t, err)
	assert.Equal(t, "runner", submission.RunnerID)
	assert.Equal(t, "r0", fake.RetryOf)
	assert.True(t, fake.Person, "what comes through the app is a person's message")
}

func TestSendMapsSelectionAndSubmission(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{Runner: "runner", Terminal: "term1"}
	usecase := newService(fake)

	submission, err := usecase.Send(t.Context(), message.SendRequest{
		Thread:    "t1",
		Selection: &message.SendSelection{Model: "opus", Effort: "high"},
	})

	require.NoError(t, err)
	assert.Equal(t, promptview.SubmissionView{RunnerID: "runner", TerminalSessionID: "term1"}, submission)
	assert.Equal(t, &agent.ChatSelection{Model: "opus", Effort: "high"}, fake.Selection)
}

func TestSendWithoutSelectionPassesNone(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{}
	usecase := newService(fake)

	_, err := usecase.Send(t.Context(), message.SendRequest{Thread: "t1"})

	require.NoError(t, err)
	assert.Nil(t, fake.Selection)
}

func TestRetractReturnsTheView(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{Retracted: agent.RetractResult{State: "retracted", Text: "hi"}}
	usecase := newService(fake)

	result, err := usecase.Retract(t.Context(), "t1", "r1", "")

	require.NoError(t, err)
	assert.Equal(t, promptview.RetractView{State: "retracted", Text: "hi"}, result)
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err       error
	Calls     []string
	Runner    string
	RetryOf   string
	Person    bool
	Selection *agent.ChatSelection
	Retracted agent.RetractResult
	Terminal  string
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Send(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
	provider string,
	selection *agent.ChatSelection,
) (
	agent.PromptSubmission,
	error,
) {
	f.RetryOf, f.Person = prompt.RetryOf(ctx), prompt.FromPerson(ctx)
	f.Selection = selection
	return agent.PromptSubmission{RunnerID: f.Runner, TerminalSessionID: f.Terminal}, f.record("send %s %s %s %s", threadID, text, requestID, provider)
}

func (f *fakeEngine) ReleaseQueue(
	_ context.Context,
	threadID string,
) error {
	return f.record("release %s", threadID)
}

func (f *fakeEngine) Retract(
	_ context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	agent.RetractResult,
	error,
) {
	return f.Retracted, f.record("retract %s %s %s", threadID, requestID, takeBack)
}

func (f *fakeEngine) Unqueue(
	_ context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	agent.RetractResult,
	error,
) {
	return f.Retracted, f.record("unqueue %s %s %s", threadID, requestID, takeBack)
}

func (f *fakeEngine) Outcomes(
	_ context.Context,
	threadID string,
	requestIDs []string,
) (
	map[string]ledgerprompt.Outcome,
	error,
) {
	return nil, f.record("outcomes %s %v", threadID, requestIDs)
}

func newService(
	fake *fakeEngine,
) message.Prompts {
	return message.New(fake)
}

type errCase struct {
	Name  string
	Run   func(message.Prompts) error
	Fail  error
	Calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake := &fakeEngine{}
	err := tc.Run(newService(fake))
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, fake.Calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, fake.Calls)

	failing := &fakeEngine{Err: errEngine}
	require.ErrorIs(t, tc.Run(newService(failing)), errEngine)
}

func sendQueued(
	id string,
) func(
	message.Prompts,
) error {
	return func(
		usecase message.Prompts,
	) error {
		return usecase.SendQueued(context.Background(), id)
	}
}
