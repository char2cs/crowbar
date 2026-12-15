package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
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
			requireEqual(t, guest.AsError(err).Kind, guest.KindInvalid)
		})
	}
}

func TestActionsTreatEmptyValuesAsNoOwner(t *testing.T) {
	r := newRig(t)
	_, err := r.act(review.ActionList, "")
	requireEqual(t, guest.AsError(err).Kind, guest.KindInvalid)
}
