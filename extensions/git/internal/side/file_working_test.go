package side_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func TestFileWorkingReadsThroughFsAndRunsNoContentDiff(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write("a.txt", "changed\n")
	runner := side.NewExecGit(repo)
	files := &side.DiskFiles{}
	got, present, err := side.NewFileWorking(runner, files).Read(repo.Dir(), "a.txt")
	readFailed := err != nil || !present
	if readFailed || got != "changed\n" {
		t.Fatalf("read = %q, %v, %v", got, present, err)
	}
	if files.Reads() != 1 {
		t.Fatalf("fs reads = %d, want 1", files.Reads())
	}
	if slices.ContainsFunc(runner.Calls(), func(call string) bool { return strings.Contains(call, "--text") }) {
		t.Fatalf("content came from the process: %v", runner.Calls())
	}
}

func TestFileWorkingAbsentFileIsNotRead(t *testing.T) {
	repo := fake.NewRepo(t)
	files := &side.DiskFiles{}
	_, present, err := side.NewFileWorking(side.NewExecGit(repo), files).Read(repo.Dir(), "missing.txt")
	readAnything := present || files.Reads() != 0
	if err != nil || readAnything {
		t.Fatalf("read present=%v err=%v reads=%d", present, err, files.Reads())
	}
}
