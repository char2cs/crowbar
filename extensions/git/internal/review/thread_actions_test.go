package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

const (
	uiPost = `{"workspace":"o1","filePath":"README.md","lineNumber":10,"startLine":8,"endLine":12,"side":"left","author":"me","isAgent":false,"body":"note"}`
)

func TestListIsEmptyWithoutThreadsAndThreadsAfterPost(t *testing.T) {
	r := newRig(t)
	requireEqual(t, r.actValue(review.ActionList, `{"workspace":"o1"}`), "[]")
	posted := decodedThread(t, r.actValue(review.ActionPost, uiPost))
	var listed []review.Thread
	requireNoError(t, codec.DecodeJSON([]byte(r.actValue(review.ActionList, `{"workspace":"o1"}`)), &listed))
	requireEqual(t, listed, []review.Thread{posted})
	requireEqual(t, r.actValue(review.ActionList, `{"workspace":"o2"}`), "[]")
}

func TestPostAnchorsWithTheWireSide(t *testing.T) {
	r := newRig(t)
	posted := decodedThread(t, r.actValue(review.ActionPost, uiPost))
	requireEqual(t, []any{posted.FilePath, posted.LineNumber, posted.StartLine, posted.EndLine, posted.Side, posted.Status},
		[]any{"README.md", 10, 8, 12, review.SideLeft, review.StatusOpen})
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
		want     review.Status
	}{
		{"true", review.StatusResolved},
		{"false", review.StatusOpen},
	}
	for _, tc := range cases {
		t.Run(tc.resolved, func(t *testing.T) {
			thread := decodedThread(t, r.actValue(review.ActionResolve,
				`{"workspace":"o1","thread":"`+posted.ID+`","resolved":`+tc.resolved+`}`))
			requireEqual(t, thread.Status, tc.want)
		})
	}
}
