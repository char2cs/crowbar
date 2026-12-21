package provider_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

func TestInvalidJSONIsReportedNotFatal(t *testing.T) {
	r := double.NewRig()
	r.GithubSignedIn()
	r.Exec.Ok(double.GhBranches, "main")
	r.Exec.Ok(double.GhPRList, "<html>")
	state, err := r.Forge.PollOnView(double.Repo, "feature")
	expect.NoError(t, err)
	expect.Equal(t, state.PR == nil, true)
	expect.Equal(t, len(r.Debug.Messages), 1)
	expect.Equal(t, strings.Contains(r.Debug.Messages[0], "parse: unmarshal"), true)
}
