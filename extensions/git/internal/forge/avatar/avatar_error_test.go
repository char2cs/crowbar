package avatar_test

import (
	"errors"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
)

func TestAvatarErrorMessages(t *testing.T) {
	cause := errors.New("denied")
	cases := []struct {
		name string
		err  *avatar.AvatarError
		want string
	}{
		{"with cause", &avatar.AvatarError{URL: "u", Reason: "fetch failed", Err: cause}, "avatar: fetch failed: u: denied"},
		{"without cause", &avatar.AvatarError{URL: "u", Reason: "image too large"}, "avatar: image too large: u"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expect.Equal(t, tc.err.Error(), tc.want)
		})
	}
	expect.Equal(t, errors.Is(&avatar.AvatarError{Err: cause}, cause), true)
}
