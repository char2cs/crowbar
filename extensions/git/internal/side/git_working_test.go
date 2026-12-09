package side_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func TestGitWorkingReadsTheWholeFileFromDiffAgainstDevNull(t *testing.T) {
	repo := fake.NewRepo(t)
	content := strings.Repeat("line\n", 500)
	repo.Write("a.txt", content)
	runner := side.NewExecGit(repo)
	got, present, err := side.NewGitWorking(runner).Read(repo.Dir(), "a.txt")
	readFailed := err != nil || !present
	if readFailed || got != content {
		t.Fatalf("read length %d, %v, %v", len(got), present, err)
	}
	if !slices.ContainsFunc(runner.Calls(), func(call string) bool {
		return strings.Contains(call, "diff --no-index --text") && strings.HasSuffix(call, "-- /dev/null a.txt")
	}) {
		t.Fatalf("calls = %v", runner.Calls())
	}
}

func TestGitWorkingMissingFileIsAbsent(t *testing.T) {
	repo := fake.NewRepo(t)
	_, present, err := side.NewGitWorking(side.NewExecGit(repo)).Read(repo.Dir(), "missing.txt")
	if err != nil || present {
		t.Fatalf("present=%v err=%v", present, err)
	}
}
