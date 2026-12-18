package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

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
		{"other owner", `{"workspace":"o2"}`, `{}`},
	}
	for _, step := range steps {
		requireEqual(t, r.actValue(review.ActionViewed, step.values), step.want)
	}
}

func TestViewedRefusesMarkAndClearTogether(t *testing.T) {
	r := newRig(t)
	_, err := r.act(review.ActionViewed, `{"workspace":"o1","mark":[{"path":"a","signature":"s"}],"clear":["b"]}`)
	requireEqual(t, problem.AsError(err).Kind, problem.KindInvalid)
}
