package toolcheck_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

type recordedStatus struct {
	published [][]toolcheck.StatusLine
}

func (s *recordedStatus) Status(lines []toolcheck.StatusLine) {
	s.published = append(s.published, lines)
}

func TestCheckerProbesEachToolWithAShortDeadline(t *testing.T) {
	exec := double.NewExec()
	exec.Ok("git --version", "git version 2.45.1\n")
	exec.Ok("gh --version", "")
	exec.Exit("gh auth status", "")
	exec.Missing("glab --version")
	sink := &recordedStatus{}
	toolcheck.NewChecker(exec, sink).Publish(double.Repo)
	var keys []string
	for _, call := range exec.Calls {
		keys = append(keys, double.KeyOf(call))
		expect.Equal(t, call.Timeout, 5*time.Second)
		expect.Equal(t, call.Cwd, double.Repo)
	}
	expect.Equal(t, keys, []string{"git --version", "gh --version", "gh auth status", "glab --version"})
	expect.Equal(t, len(sink.published), 1)
}

func TestCheckerNeedsASpaceRoot(t *testing.T) {
	exec := double.NewExec()
	sink := &recordedStatus{}
	toolcheck.NewChecker(exec, sink).Publish("")
	expect.Equal(t, len(exec.Calls), 0)
	expect.Equal(t, len(sink.published), 0)
}
