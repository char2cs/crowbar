package thread_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
)

func TestThreadPostAnchorsAnAgentComment(t *testing.T) {
	source := &recordedReview{}
	posting := tool.Posting{
		Comment:   tool.Comment{Author: "claude", ProviderID: "claude", ChatID: "chat-1", Body: "nit"},
		FilePath:  "a.go",
		StartLine: 2,
		EndLine:   3,
		Side:      tool.SideRight,
	}
	thread, err := wire.NewDeps(wire.Ports{Reviews: source, Comments: source}).Writer.Post("o", posting)
	want := []review.PostInput{{
		Comment:    review.Comment{Author: "claude", IsAgent: true, ProviderID: "claude", ChatID: "chat-1", Body: "nit"},
		FilePath:   "a.go",
		LineNumber: 3,
		StartLine:  2,
		EndLine:    3,
		Side:       review.SideRight,
	}}
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	if thread.ID != "t1" {
		t.Fatalf("thread = %+v", thread)
	}
	if !reflect.DeepEqual(source.posted, want) {
		t.Fatalf("posted %+v, want %+v", source.posted, want)
	}
}

func TestThreadReplyAndResolveReachTheReviewService(t *testing.T) {
	source := &recordedReview{}
	writer := wire.NewDeps(wire.Ports{Reviews: source, Comments: source}).Writer
	if err := writer.Reply("o", "t1", tool.Comment{Author: "claude", Body: "done"}); err != nil {
		t.Fatalf("reply: %v", err)
	}
	if err := writer.Resolve("o", "t1"); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	wantReply := []review.Comment{{Author: "claude", IsAgent: true, Body: "done"}}
	if !reflect.DeepEqual(source.replied, wantReply) {
		t.Fatalf("replied %+v, want %+v", source.replied, wantReply)
	}
	if !slices.Equal(source.resolved, []string{"t1"}) {
		t.Fatalf("resolved %v", source.resolved)
	}
}

func TestThreadWriterPropagatesReviewFailures(t *testing.T) {
	source := &recordedReview{err: errors.New("down")}
	writer := wire.NewDeps(wire.Ports{Comments: source}).Writer
	_, postErr := writer.Post("o", tool.Posting{})
	replyErr := writer.Reply("o", "t1", tool.Comment{})
	resolveErr := writer.Resolve("o", "t1")
	for _, err := range []error{postErr, replyErr, resolveErr} {
		if !errors.Is(err, source.err) {
			t.Errorf("err = %v, want the review failure", err)
		}
	}
}
