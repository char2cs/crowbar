package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestActionsRejectValuesThatAreNotJSON(t *testing.T) {
	r := newRig(t)
	for _, id := range []string{
		review.ActionList,
		review.ActionPost,
		review.ActionReply,
		review.ActionResolve,
		review.ActionDeleteThread,
		review.ActionDeleteMessage,
		review.ActionEditMessage,
		review.ActionViewed,
	} {
		t.Run(id, func(t *testing.T) {
			_, err := r.act(id, "{")
			requireEqual(t, problem.AsError(err).Kind, problem.KindInvalid)
		})
	}
}

func TestACallWithoutAFolderHasNoReview(t *testing.T) {
	r := newRig(t)
	_, err := r.actAs(invocation.Call{}, review.ActionList, "")
	requireEqual(t, problem.AsError(err).Kind, problem.KindInvalid)
}
