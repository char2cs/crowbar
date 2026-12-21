package avatar_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
)

func TestAvatarErrorMessages(t *testing.T) {
	cause := errors.New("denied")
	cases := []struct {
		name string
		err  *avatar.Error
		want string
	}{
		{"with cause", &avatar.Error{URL: "u", Reason: "fetch failed", Err: cause}, "avatar: fetch failed: u: denied"},
		{"without cause", &avatar.Error{URL: "u", Reason: "image too large"}, "avatar: image too large: u"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expect.Equal(t, tc.err.Error(), tc.want)
		})
	}
	expect.Equal(t, errors.Is(&avatar.Error{Err: cause}, cause), true)
}
