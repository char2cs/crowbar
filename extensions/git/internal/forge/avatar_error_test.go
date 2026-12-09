package forge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

func TestAvatarErrorMessages(t *testing.T) {
	cause := errors.New("denied")
	cases := []struct {
		name string
		err  *forge.AvatarError
		want string
	}{
		{"with cause", &forge.AvatarError{URL: "u", Reason: "fetch failed", Err: cause}, "avatar: fetch failed: u: denied"},
		{"without cause", &forge.AvatarError{URL: "u", Reason: "image too large"}, "avatar: image too large: u"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tc.err.Error(), tc.want)
		})
	}
	requireEqual(t, errors.Is(&forge.AvatarError{Err: cause}, cause), true)
}
