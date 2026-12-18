package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestActionErrorsMapToGuestKinds(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("hi"))
	cases := []struct {
		name   string
		id     string
		values string
		want   problem.ErrorKind
	}{
		{"unknown thread", review.ActionResolve, `{"workspace":"o1","thread":"nope","resolved":true}`, problem.KindNotFound},
		{"missing owner", review.ActionList, `{}`, problem.KindInvalid},
		{"incomplete anchor", review.ActionPost, `{"workspace":"o1","filePath":"","lineNumber":2,"side":"right","body":"x"}`, problem.KindInvalid},
		{"unknown message", review.ActionDeleteMessage, `{"workspace":"o1","thread":"` + posted.ID + `","message":"nope"}`, problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := r.act(tc.id, tc.values)
			requireEqual(t, problem.AsError(err).Kind, tc.want)
		})
	}
}
