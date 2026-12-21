package reply_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	answerpkg "github.com/char2cs/crowbar/api/internal/app/usecase/thread/reply"
)

func TestAnswers(t *testing.T) {
	t.Parallel()

	answer := func(req answerpkg.AnswerRequest) func(answerpkg.Answers) error {
		return func(usecase answerpkg.Answers) error {
			return usecase.Answer(t.Context(), req)
		}
	}
	wait := func(
		id string,
		answerID string,
	) func(answerpkg.Answers) error {
		return func(usecase answerpkg.Answers) error {
			return usecase.AnswerTerminalWait(t.Context(), id, answerID)
		}
	}
	valid := answerpkg.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"yes"}, Reason: "ok", Content: []byte("x")}
	runErrCases(t, []errCase{
		{Name: "answer", Run: answer(valid), Calls: []string{"answer t1 c1 [yes] ok 1"}},
		{Name: "no thread", Run: answer(answerpkg.AnswerRequest{Choice: "c1", Options: []string{"yes"}}), Fail: threadargument.ErrThreadRequired},
		{Name: "terminal wait", Run: wait("t1", "a1"), Calls: []string{"terminal-wait t1 a1"}},
		{Name: "terminal wait without thread", Run: wait("", "a1"), Fail: threadargument.ErrThreadRequired},
		{Name: "terminal wait without answer", Run: wait("t1", ""), Fail: answerpkg.ErrAnswerRequired},
	})
}

func TestAnswerRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	answer := func(req answerpkg.AnswerRequest) func(answerpkg.Answers) error {
		return func(usecase answerpkg.Answers) error {
			return usecase.Answer(t.Context(), req)
		}
	}
	atLimit := strings.Repeat("r", 4096)
	runErrCases(t, []errCase{
		{Name: "no choice", Run: answer(answerpkg.AnswerRequest{Thread: "t1", Options: []string{"a"}}), Fail: answerpkg.ErrChoiceRequired},
		{Name: "no options", Run: answer(answerpkg.AnswerRequest{Thread: "t1", Choice: "c1"}), Fail: answerpkg.ErrOptionsRequired},
		{
			Name: "reason too long",
			Run:  answer(answerpkg.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"a"}, Reason: atLimit + "r"}),
			Fail: answerpkg.ErrReasonTooLong,
		},
		{
			Name: "content too long",
			Run:  answer(answerpkg.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"a"}, Content: make([]byte, 64*1024+1)}),
			Fail: answerpkg.ErrContentTooLong,
		},
		{
			Name:  "reason at the limit",
			Run:   answer(answerpkg.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"a"}, Reason: atLimit}),
			Calls: []string{"answer t1 c1 [a] " + atLimit + " 0"},
		},
	})
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err   error
	Calls []string
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Answer(
	_ context.Context,
	threadID string,
	choiceID string,
	optionIDs []string,
	reason string,
	content []byte,
) error {
	return f.record("answer %s %s %v %s %d", threadID, choiceID, optionIDs, reason, len(content))
}

func (f *fakeEngine) AnswerTerminalWait(
	_ context.Context,
	threadID string,
	answerID string,
) error {
	return f.record("terminal-wait %s %s", threadID, answerID)
}

func newService(
	fake *fakeEngine,
) answerpkg.Answers {
	return answerpkg.New(fake)
}

type errCase struct {
	Name  string
	Run   func(answerpkg.Answers) error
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
