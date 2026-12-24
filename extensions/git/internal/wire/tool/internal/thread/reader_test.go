package thread_test

import (
	"errors"
	"reflect"
	"testing"

	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	thread "github.com/char2cs/crowbar/extensions/git/internal/tool/thread"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
)

type recordedReview struct {
	listed   []discussion.Thread
	posted   []discussion.PostInput
	replied  []discussion.Comment
	resolved []string
	err      error
}

func (r *recordedReview) List(
	string,
	bool,
) (
	threads []discussion.Thread,
	err error,
) {
	return r.listed, r.err
}

func (r *recordedReview) Post(
	_ string,
	in discussion.PostInput,
) (
	item discussion.Thread,
	err error,
) {
	r.posted = append(r.posted, in)
	return discussion.Thread{ID: "t1", FilePath: in.FilePath, StartLine: in.StartLine, EndLine: in.EndLine, Side: in.Side}, r.err
}

func (r *recordedReview) Reply(
	_ string,
	_ string,
	in discussion.Comment,
) (
	item discussion.Thread,
	err error,
) {
	r.replied = append(r.replied, in)
	return discussion.Thread{}, r.err
}

func (r *recordedReview) Resolve(
	_ string,
	id string,
) (
	item discussion.Thread,
	err error,
) {
	r.resolved = append(r.resolved, id)
	return discussion.Thread{}, r.err
}

func TestThreadListViewsReviewThreads(t *testing.T) {
	source := &recordedReview{listed: []discussion.Thread{
		{
			ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 2, Side: discussion.SideLeft, Status: discussion.StatusResolved,
			Messages: []discussion.Message{{Author: "ada", Body: "hi"}, {Author: "claude", IsAgent: true, Body: "ok"}},
		},
		{ID: "t2", Status: discussion.StatusOpen},
	}}
	got, err := wire.NewDeps(wire.Ports{Reviews: source, Comments: source}).Reader.List("o", false)
	want := []thread.Thread{
		{
			ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 2, Side: thread.SideLeft, IsResolved: true,
			Messages: []thread.Message{{Author: "ada", Body: "hi"}, {Author: "claude", IsAgent: true, Body: "ok"}},
		},
		{ID: "t2", Messages: []thread.Message{}},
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
	_, err := wire.NewDeps(wire.Ports{Reviews: source}).Reader.List("o", false)
	if !errors.Is(err, source.err) {
		t.Fatalf("err = %v, want the review failure", err)
	}
}
