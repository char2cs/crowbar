package forge_test

import (
	"strings"
	"testing"
)

func TestInvalidJSONIsReportedNotFatal(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.ok(ghBranches, "main")
	r.exec.ok(ghPRList, "<html>")
	state, err := r.forge.PollOnView(repo, "feature")
	requireNoError(t, err)
	requireEqual(t, state.PR == nil, true)
	requireEqual(t, len(r.debug.messages), 1)
	requireEqual(t, strings.Contains(r.debug.messages[0], "parse: unmarshal"), true)
}
