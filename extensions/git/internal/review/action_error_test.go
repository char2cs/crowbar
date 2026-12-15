package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestActionErrorsMapToGuestKinds(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("hi"))
	cases := []struct {
		name   string
		id     string
		values string
		want   guest.ErrorKind
	}{
		{"unknown thread", review.ActionResolve, `{"workspace":"o1","thread":"nope","resolved":true}`, guest.KindNotFound},
		{"missing owner", review.ActionList, `{}`, guest.KindInvalid},
		{"incomplete anchor", review.ActionPost, `{"workspace":"o1","filePath":"","lineNumber":2,"side":"right","body":"x"}`, guest.KindInvalid},
		{"unknown message", review.ActionDeleteMessage, `{"workspace":"o1","thread":"` + posted.ID + `","message":"nope"}`, guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := r.act(tc.id, tc.values)
			requireEqual(t, guest.AsError(err).Kind, tc.want)
		})
	}
}
