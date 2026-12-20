package kind_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
)

func TestKindOf(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   kind.Kind
	}{
		{"github https", "https://github.com/acme/app.git", kind.GitHub},
		{"github ssh", "git@github.com:acme/app.git", kind.GitHub},
		{"github uppercase", "https://GitHub.com/acme/app", kind.GitHub},
		{"gitlab.com", "https://gitlab.com/acme/app.git", kind.GitLab},
		{"self hosted gitlab", "git@gitlab.example.org:acme/app.git", kind.GitLab},
		{"other host", "https://bitbucket.org/acme/app.git", kind.None},
		{"empty", "", kind.None},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expect.Equal(t, kind.Of(tc.remote), tc.want)
		})
	}
}
