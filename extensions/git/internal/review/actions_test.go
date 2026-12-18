package review_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func (r *rig) act(
	id string,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	r.t.Helper()
	handler, found := r.service.Actions()[id]
	if !found {
		r.t.Fatalf("no action %s", id)
	}
	return handler(invocation.Call{}, values)
}

func (r *rig) actValue(
	id string,
	values string,
) (value string) {
	r.t.Helper()
	result, err := r.act(id, values)
	requireNoError(r.t, err)
	return result.Value
}

func decodedThread(
	t *testing.T,
	value string,
) (thread review.Thread) {
	t.Helper()
	requireNoError(t, codec.DecodeJSON([]byte(value), &thread))
	return thread
}

func TestActionsAreTheEightReviewIds(t *testing.T) {
	r := newRig(t)
	got := slices.Sorted(maps.Keys(r.service.Actions()))
	want := []string{
		"git.review-delete-message",
		"git.review-delete-thread",
		"git.review-edit-message",
		"git.review-list",
		"git.review-post",
		"git.review-reply",
		"git.review-resolve",
		"git.viewed",
	}
	requireEqual(t, got, want)
}
