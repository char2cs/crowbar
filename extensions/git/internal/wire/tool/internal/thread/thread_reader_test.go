package thread_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
)

type recordedReview struct {
	listed   []review.Thread
	posted   []review.PostInput
	replied  []review.Comment
	resolved []string
	err      error
}

func (r *recordedReview) List(string) (
	threads []review.Thread,
	err error,
) {
	return r.listed, r.err
}

func (r *recordedReview) Post(
	_ string,
	in review.PostInput,
) (
	thread review.Thread,
	err error,
) {
	r.posted = append(r.posted, in)
	return review.Thread{ID: "t1", FilePath: in.FilePath, StartLine: in.StartLine, EndLine: in.EndLine, Side: in.Side}, r.err
}

func (r *recordedReview) Reply(
	_ string,
	_ string,
	in review.Comment,
) (
	thread review.Thread,
	err error,
) {
	r.replied = append(r.replied, in)
	return review.Thread{}, r.err
}

func (r *recordedReview) Resolve(
	_ string,
	id string,
) (
	thread review.Thread,
	err error,
) {
	r.resolved = append(r.resolved, id)
	return review.Thread{}, r.err
}

func TestThreadListViewsReviewThreads(t *testing.T) {
	source := &recordedReview{listed: []review.Thread{
		{
			ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 2, Side: review.SideLeft, Status: review.StatusResolved,
			Messages: []review.Message{{Author: "ada", Body: "hi"}, {Author: "claude", IsAgent: true, Body: "ok"}},
		},
		{ID: "t2", Status: review.StatusOpen},
	}}
	got, err := wire.NewDeps(wire.Ports{Reviews: source, Comments: source}).Reader.List("o")
	want := []tool.Thread{
		{
			ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 2, Side: tool.SideLeft, IsResolved: true,
			Messages: []tool.Message{{Author: "ada", Body: "hi"}, {Author: "claude", IsAgent: true, Body: "ok"}},
		},
		{ID: "t2", Messages: []tool.Message{}},
	}
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestThreadListPropagatesReviewFailures(t *testing.T) {
	source := &recordedReview{err: errors.New("down")}
	_, err := wire.NewDeps(wire.Ports{Reviews: source}).Reader.List("o")
	if !errors.Is(err, source.err) {
		t.Fatalf("err = %v, want the review failure", err)
	}
}
