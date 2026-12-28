package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
)

func (r *rig) marks(
	t *testing.T,
	owner string,
) map[string]string {
	t.Helper()
	page, err := r.service.Viewed(owner, "")
	requireNoError(t, err)
	return page.Marks
}

func TestViewedMarksBelongToTheirOwnerAndNotToTheThreadList(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}}))
	requireEqual(t, r.marks(t, ownerTwo), map[string]string{})
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []discussion.Thread{})
}

func TestViewedMarksSurviveAThreadWrite(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}}))
	r.post(t, lineComment("hello"))
	requireEqual(t, r.marks(t, ownerOne), map[string]string{"a.go": "1"})
}

func TestViewedDispatchesByTheRequest(t *testing.T) {
	r := newRig(t)
	steps := []struct {
		name   string
		values string
		want   string
	}{
		{"read empty", `{"workspace":"o1"}`, `{"workspace":"o1","marks":{},"next":null}`},
		{"mark", `{"workspace":"o1","mark":[{"path":"a.ts","signature":"M||1|0"},{"path":"b.ts","signature":"A||2|0"}]}`, `null`},
		{"read", `{"workspace":"o1"}`, `{"workspace":"o1","marks":{"a.ts":"M||1|0","b.ts":"A||2|0"},"next":null}`},
		{"clear", `{"workspace":"o1","clear":["a.ts"]}`, `null`},
		{"read again", `{"workspace":"o1"}`, `{"workspace":"o1","marks":{"b.ts":"A||2|0"},"next":null}`},
		{"read past the end", `{"workspace":"o1","from":"zz"}`, `{"workspace":"o1","marks":{},"next":null}`},
	}
	for _, step := range steps {
		requireEqual(t, r.actValue(review.ActionViewed, step.values), step.want)
	}
	other, err := r.actAs(invocation.Call{OwnedFolder: ownerTwo}, review.ActionViewed, "")
	requireNoError(t, err)
	requireEqual(t, other.Value, `{"workspace":"o2","marks":{},"next":null}`)
}

func TestViewedRefusesMarkAndClearTogether(t *testing.T) {
	r := newRig(t)
	_, err := r.act(review.ActionViewed, `{"workspace":"o1","mark":[{"path":"a","signature":"s"}],"clear":["b"]}`)
	requireEqual(t, problem.AsError(err).Kind, problem.KindInvalid)
}
