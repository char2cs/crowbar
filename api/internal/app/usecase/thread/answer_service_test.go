package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestAnswers(t *testing.T) {
	t.Parallel()

	answer := func(req thread.AnswerRequest) func(thread.Usecase) error {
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
	valid := thread.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"yes"}, Reason: "ok", Content: []byte("x")}
	runErrCases(t, []errCase{
		{name: "answer", run: answer(valid), calls: []string{"answer t1 c1 [yes] ok 1"}},
		{name: "no thread", run: answer(thread.AnswerRequest{Choice: "c1", Options: []string{"yes"}}), fail: thread.ErrThreadRequired},
		{name: "terminal wait", run: wait("t1", "a1"), calls: []string{"terminal-wait t1 a1"}},
		{name: "terminal wait without thread", run: wait("", "a1"), fail: thread.ErrThreadRequired},
		{name: "terminal wait without answer", run: wait("t1", ""), fail: thread.ErrAnswerRequired},
	})
}
