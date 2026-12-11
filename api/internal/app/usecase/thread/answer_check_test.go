package thread_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestAnswerRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	answer := func(req thread.AnswerRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Answers.Answer(t.Context(), req)
		}
	}
	atLimit := strings.Repeat("r", 4096)
	runErrCases(t, []errCase{
		{name: "no choice", run: answer(thread.AnswerRequest{Thread: "t1", Options: []string{"a"}}), fail: thread.ErrChoiceRequired},
		{name: "no options", run: answer(thread.AnswerRequest{Thread: "t1", Choice: "c1"}), fail: thread.ErrOptionsRequired},
		{
			name: "reason too long",
			run:  answer(thread.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"a"}, Reason: atLimit + "r"}),
			fail: thread.ErrReasonTooLong,
		},
		{
			name: "content too long",
			run:  answer(thread.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"a"}, Content: make([]byte, 64*1024+1)}),
			fail: thread.ErrContentTooLong,
		},
		{
			name:  "reason at the limit",
			run:   answer(thread.AnswerRequest{Thread: "t1", Choice: "c1", Options: []string{"a"}, Reason: atLimit}),
			calls: []string{"answer t1 c1 [a] " + atLimit + " 0"},
		},
	})
}
