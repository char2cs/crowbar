package answer_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	answerpkg "github.com/char2cs/crowbar/api/internal/app/usecase/thread/answer"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
)

func TestAnswers(t *testing.T) {
	t.Parallel()

	answer := func(req answerpkg.AnswerRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Answers.Answer(t.Context(), req)
		}
	}
	wait := func(
		id string,
		answerID string,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Answers.AnswerTerminalWait(t.Context(), id, answerID)
		}
	}
	valid := answerpkg.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"yes"}, Reason: "ok", Content: []byte("x")}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "answer", Run: answer(valid), Calls: []string{"answer t1 c1 [yes] ok 1"}},
		{Name: "no thread", Run: answer(answerpkg.AnswerRequest{Choice: "c1", Options: []string{"yes"}}), Fail: threadargument.ErrThreadRequired},
		{Name: "terminal wait", Run: wait("t1", "a1"), Calls: []string{"terminal-wait t1 a1"}},
		{Name: "terminal wait without thread", Run: wait("", "a1"), Fail: threadargument.ErrThreadRequired},
		{Name: "terminal wait without answer", Run: wait("t1", ""), Fail: answerpkg.ErrAnswerRequired},
	})
}

func TestAnswerRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	answer := func(req answerpkg.AnswerRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Answers.Answer(t.Context(), req)
		}
	}
	atLimit := strings.Repeat("r", 4096)
	spy.RunErrCases(t, []spy.ErrCase{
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
