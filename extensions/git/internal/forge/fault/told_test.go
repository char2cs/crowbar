package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

type toldCase struct {
	name   string
	stderr string
	want   problem.Error
}

func (tc toldCase) check(t *testing.T) {
	got, found := fault.Told(fault.GitHub(), tc.stderr)
	expect.Equal(t, found, tc.want.Kind != "")
	expect.Equal(t, got, tc.want)
}

func TestToldGivesEachFailureItsOwnSentence(t *testing.T) {
	signedOut := problem.Error{Kind: problem.KindUnavailable, Message: "gh isn't signed in to GitHub. Run `gh auth login` in a terminal."}
	denied := problem.Error{Kind: problem.KindRefused, Message: "GitHub gives your sign-in no access to this. Check the repository and what your account may do there."}
	offline := problem.Error{Kind: problem.KindUnavailable, Message: "GitHub can't be reached. Check the network."}
	limited := problem.Error{Kind: problem.KindUnavailable, Message: "GitHub's rate limit is reached. Try again later."}
	cases := []toldCase{
		{"asks for a login", "gh: To get started with GitHub CLI, please run:  gh auth login", signedOut},
		{"not logged in", "gh: not logged in (flows fake)", signedOut},
		{"bad token", "gh: Bad credentials (HTTP 401)", signedOut},
		{"git password refused", "fatal: Authentication failed for 'https://github.com/a/b/'", signedOut},
		{"forbidden", "gh: Resource not accessible (HTTP 403)", denied},
		{"hidden", "gh: Not Found (HTTP 404)", denied},
		{"ssh key", "git@github.com: Permission denied (publickey).", denied},
		{"rate limit", "gh: API rate limit exceeded (HTTP 403)", limited},
		{"gh offline", "error connecting to api.github.com", offline},
		{"git offline", "fatal: unable to access 'https://github.com/a/b/': Could not resolve host: github.com", offline},
		{"dial", "Get \"https://gitlab.com\": dial tcp: lookup gitlab.com: no such host", offline},
		{"git cannot connect", "fatal: unable to access 'http://h/': Failed to connect to h port 80", offline},
		{"something else", "gh: Validation Failed (HTTP 422)", problem.Error{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
