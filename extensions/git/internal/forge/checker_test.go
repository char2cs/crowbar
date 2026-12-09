package forge_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

type recordedStatus struct {
	published [][]forge.StatusLine
}

func (s *recordedStatus) Status(lines []forge.StatusLine) {
	s.published = append(s.published, lines)
}

func TestCheckerProbesEachToolWithAShortDeadline(t *testing.T) {
	exec := newScriptedExec()
	exec.ok("git --version", "git version 2.45.1\n")
	exec.ok("gh --version", "")
	exec.exit("gh auth status", "")
	exec.missing("glab --version")
	sink := &recordedStatus{}
	forge.NewChecker(exec, sink).Publish(repo)
	var keys []string
	for _, call := range exec.calls {
		keys = append(keys, keyOf(call))
		requireEqual(t, call.Timeout, 5*time.Second)
		requireEqual(t, call.Cwd, repo)
	}
	requireEqual(t, keys, []string{"git --version", "gh --version", "gh auth status", "glab --version"})
	requireEqual(t, len(sink.published), 1)
}
