package check_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/check"
)

type recordedStatus struct {
	published [][]check.StatusLine
}

func (s *recordedStatus) Status(lines []check.StatusLine) {
	s.published = append(s.published, lines)
}

func TestCheckerProbesEachToolWithAShortDeadline(t *testing.T) {
	exec := double.NewExec()
	exec.Ok("git --version", "git version 2.45.1\n")
	exec.Ok("gh --version", "")
	exec.Exit("gh auth status", "")
	exec.Missing("glab --version")
	sink := &recordedStatus{}
	check.NewChecker(exec, sink).Publish(double.Repo)
	var keys []string
	for _, call := range exec.Calls {
		keys = append(keys, double.KeyOf(call))
		expect.Equal(t, call.Timeout, 5*time.Second)
		expect.Equal(t, call.Cwd, double.Repo)
	}
	expect.Equal(t, keys, []string{"git --version", "gh --version", "gh auth status", "glab --version"})
	expect.Equal(t, len(sink.published), 1)
}
