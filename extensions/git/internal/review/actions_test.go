package review_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

func (r *rig) act(
	id string,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	r.t.Helper()
	return r.actAs(invocation.Call{OwnedFolder: ownerOne}, id, values)
}

func (r *rig) actAs(
	call invocation.Call,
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
	return handler(call, values)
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
) (thread discussion.Thread) {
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

const (
	uiPost = `{"workspace":"a-thread-id","filePath":"README.md","lineNumber":10,"startLine":8,"endLine":12,"side":"left","author":"me","isAgent":false,"body":"note"}`
)

func TestListIsEmptyWithoutThreadsAndThreadsAfterPost(t *testing.T) {
	r := newRig(t)
	requireEqual(t, r.actValue(review.ActionList, `{"workspace":"o1"}`), "[]")
	posted := decodedThread(t, r.actValue(review.ActionPost, uiPost))
	var listed []discussion.Thread
	requireNoError(t, codec.DecodeJSON([]byte(r.actValue(review.ActionList, `{"workspace":"o1"}`)), &listed))
	requireEqual(t, listed, []discussion.Thread{posted})
	other, err := r.actAs(invocation.Call{OwnedFolder: ownerTwo}, review.ActionList, `{"workspace":"o1"}`)
	requireNoError(t, err)
	requireEqual(t, other.Value, "[]")
}

type ownerCase struct {
	name string
	call invocation.Call
}

func (tc ownerCase) run(t *testing.T) {
	r := newRig(t)
	_, err := r.actAs(tc.call, review.ActionPost, uiPost)
	requireNoError(t, err)
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, len(listed), 1)
}

func TestACommentBelongsToTheFolderOfTheCallWhateverThePageSends(t *testing.T) {
	cases := []ownerCase{
		{name: "the folder the thread owns", call: invocation.Call{OwnedFolder: ownerOne, FolderKey: ownerTwo}},
		{name: "the folder the thread sits in", call: invocation.Call{FolderKey: ownerOne}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPostAnchorsWithTheWireSide(t *testing.T) {
	r := newRig(t)
	posted := decodedThread(t, r.actValue(review.ActionPost, uiPost))
	requireEqual(t, []any{posted.FilePath, posted.LineNumber, posted.StartLine, posted.EndLine, posted.Side, posted.Status},
		[]any{"README.md", 10, 8, 12, discussion.SideLeft, discussion.StatusOpen})
	requireEqual(t, posted.Messages[0].Author, "me")
	requireEqual(t, posted.Messages[0].Body, "note")
}

func TestReplyEditDeleteMessageAndThreadFollowTheUiPayloads(t *testing.T) {
	r := newRig(t)
	posted := decodedThread(t, r.actValue(review.ActionPost, uiPost))
	replied := decodedThread(t, r.actValue(review.ActionReply,
		`{"workspace":"o1","thread":"`+posted.ID+`","author":"me","isAgent":false,"body":"again"}`))
	requireEqual(t, bodies(replied), []string{"note", "again"})
	edited := decodedThread(t, r.actValue(review.ActionEditMessage,
		`{"workspace":"o1","thread":"`+posted.ID+`","message":"`+replied.Messages[1].ID+`","body":"edited"}`))
	requireEqual(t, bodies(edited), []string{"note", "edited"})
	trimmed := decodedThread(t, r.actValue(review.ActionDeleteMessage,
		`{"workspace":"o1","thread":"`+posted.ID+`","message":"`+replied.Messages[1].ID+`"}`))
	requireEqual(t, bodies(trimmed), []string{"note"})
	requireEqual(t, r.actValue(review.ActionDeleteThread, `{"workspace":"o1","thread":"`+posted.ID+`"}`), "null")
	requireEqual(t, r.actValue(review.ActionList, `{"workspace":"o1"}`), "[]")
}

func TestResolveCarriesTheResolvedFlagBothWays(t *testing.T) {
	r := newRig(t)
	posted := decodedThread(t, r.actValue(review.ActionPost, uiPost))
	cases := []struct {
		resolved string
		want     discussion.Status
	}{
		{"true", discussion.StatusResolved},
		{"false", discussion.StatusOpen},
	}
	for _, tc := range cases {
		t.Run(tc.resolved, func(t *testing.T) {
			thread := decodedThread(t, r.actValue(review.ActionResolve,
				`{"workspace":"o1","thread":"`+posted.ID+`","resolved":`+tc.resolved+`}`))
			requireEqual(t, thread.Status, tc.want)
		})
	}
}
