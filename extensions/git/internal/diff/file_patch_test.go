package diff_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestPatchReadsOneFile(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("a.txt", "a\nb\n")
	repo.Write("other.txt", "x\n")
	repo.Git("add", "other.txt")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "a.txt", 0)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if !strings.Contains(patch.Text, "+b\n") {
		t.Fatalf("patch misses the change: %q", patch.Text)
	}
	if strings.Contains(patch.Text, "other.txt") {
		t.Fatalf("patch reads another file: %q", patch.Text)
	}
	if patch.Lines != strings.Count(patch.Text, "\n") || patch.Truncated {
		t.Fatalf("patch = %+v", patch)
	}
}

func TestPatchTreatsThePathAsLiteral(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("*.txt", "star\n")
	repo.Git("add", "--", "*.txt")
	repo.Write("a.txt", "a\nb\n")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "*.txt", 0)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if !strings.Contains(patch.Text, "+star") || strings.Contains(patch.Text, "+b") {
		t.Fatalf("patch = %q", patch.Text)
	}
}

func TestPatchRefusesAnEmptyPath(t *testing.T) {
	repo := fake.NewRepo(t)
	var invalid diff.InvalidError
	if _, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), "HEAD", "", 0); !errors.As(err, &invalid) {
		t.Fatalf("error = %v, want an invalid error", err)
	}
}
