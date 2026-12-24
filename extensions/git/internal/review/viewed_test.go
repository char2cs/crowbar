package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
)

func TestViewedStartsEmptyNotNil(t *testing.T) {
	r := newRig(t)
	marks, err := r.service.Viewed(ownerOne)
	requireNoError(t, err)
	requireEqual(t, marks, map[string]string{})
}

func TestViewedMarksAreSetReplacedAndCleared(t *testing.T) {
	r := newRig(t)
	marked, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{
		{Path: "a.go", Signature: "M||1|0"},
		{Path: "dir/b.go", Signature: "A||2|0"},
	})
	requireNoError(t, err)
	requireEqual(t, marked, map[string]string{"a.go": "M||1|0", "dir/b.go": "A||2|0"})
	remarked, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "M||5|0"}})
	requireNoError(t, err)
	requireEqual(t, remarked, map[string]string{"a.go": "M||5|0", "dir/b.go": "A||2|0"})
	cleared, err := r.service.ClearViewed(ownerOne, []string{"dir/b.go", "never-marked"})
	requireNoError(t, err)
	requireEqual(t, cleared, map[string]string{"a.go": "M||5|0"})
	stored, err := r.service.Viewed(ownerOne)
	requireNoError(t, err)
	requireEqual(t, stored, cleared)
}

func TestViewedMarksBelongToTheirOwnerAndNotToTheThreadList(t *testing.T) {
	r := newRig(t)
	_, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}})
	requireNoError(t, err)
	other, err := r.service.Viewed(ownerTwo)
	requireNoError(t, err)
	requireEqual(t, other, map[string]string{})
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []discussion.Thread{})
}

func TestViewedMarksSurviveAThreadWrite(t *testing.T) {
	r := newRig(t)
	_, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}})
	requireNoError(t, err)
	r.post(t, lineComment("hello"))
	marks, err := r.service.Viewed(ownerOne)
	requireNoError(t, err)
	requireEqual(t, marks, map[string]string{"a.go": "1"})
}

func TestViewedMarksSurviveAConcurrentWriter(t *testing.T) {
	r := newRig(t)
	_, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}})
	requireNoError(t, err)
	r.host.Storage.RaceWrite("review/o1/viewed", []byte(`{"a.go":"1","other.go":"2"}`))
	marks, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "b.go", Signature: "3"}})
	requireNoError(t, err)
	requireEqual(t, marks, map[string]string{"a.go": "1", "other.go": "2", "b.go": "3"})
}

func TestViewedDispatchesByTheRequest(t *testing.T) {
	r := newRig(t)
	steps := []struct {
		name   string
		values string
		want   string
	}{
		{"read empty", `{"workspace":"o1"}`, `{}`},
		{"mark", `{"workspace":"o1","mark":[{"path":"a.ts","signature":"M||1|0"},{"path":"b.ts","signature":"A||2|0"}]}`, `{"a.ts":"M||1|0","b.ts":"A||2|0"}`},
		{"read", `{"workspace":"o1"}`, `{"a.ts":"M||1|0","b.ts":"A||2|0"}`},
		{"clear", `{"workspace":"o1","clear":["a.ts"]}`, `{"b.ts":"A||2|0"}`},
	}
	for _, step := range steps {
		requireEqual(t, r.actValue(review.ActionViewed, step.values), step.want)
	}
	other, err := r.actAs(invocation.Call{OwnedFolder: ownerTwo}, review.ActionViewed, "")
	requireNoError(t, err)
	requireEqual(t, other.Value, `{}`)
}

func TestViewedRefusesMarkAndClearTogether(t *testing.T) {
	r := newRig(t)
	_, err := r.act(review.ActionViewed, `{"workspace":"o1","mark":[{"path":"a","signature":"s"}],"clear":["b"]}`)
	requireEqual(t, problem.AsError(err).Kind, problem.KindInvalid)
}
