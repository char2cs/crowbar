package hosting_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

type openCase struct {
	name  string
	kind  kind.Kind
	host  string
	asked string
}

func (tc openCase) run(t *testing.T) {
	exec := double.NewExec()
	forge, err := hosting.Open(exec, locate.Repository{Root: "/r", Slug: "a/b", Host: tc.host, Kind: tc.kind})
	expect.Equal(t, err, nil)
	_, err = forge.PullRequest(1)
	expect.Equal(t, err != nil, true)
	expect.Equal(t, double.KeyOf(exec.Calls[0]), tc.asked)
}

func TestOpenSpeaksToTheForgeOfTheRemote(t *testing.T) {
	cases := []openCase{
		{"github", kind.GitHub, "github.com", "gh api --hostname github.com user"},
		{"gitlab", kind.GitLab, "git.gitlab.example", "glab api --hostname git.gitlab.example user"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
