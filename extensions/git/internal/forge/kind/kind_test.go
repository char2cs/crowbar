package kind_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
)

func TestKindOf(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   kind.Kind
	}{
		{"github https", "https://github.com/acme/app.git", kind.KindGitHub},
		{"github ssh", "git@github.com:acme/app.git", kind.KindGitHub},
		{"github uppercase", "https://GitHub.com/acme/app", kind.KindGitHub},
		{"gitlab.com", "https://gitlab.com/acme/app.git", kind.KindGitLab},
		{"self hosted gitlab", "git@gitlab.example.org:acme/app.git", kind.KindGitLab},
		{"other host", "https://bitbucket.org/acme/app.git", kind.KindNone},
		{"empty", "", kind.KindNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			double.Equal(t, kind.KindOf(tc.remote), tc.want)
		})
	}
}
