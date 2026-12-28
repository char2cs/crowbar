package commit_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

func staging(removed string) (w *integration.World) {
	w = integration.NewWorld()
	w.Script("/w/a", removed, "diff", "--cached", "--no-renames", "--diff-filter=D", "--name-only", "-z")
	w.Script("/w/a", "", "ls-files", "--others", "--exclude-standard", "-z")
	return w
}

func TestStageTakesThePathsThatAreNotStagedRemovals(t *testing.T) {
	w := staging("gone.txt\x00")
	req := commit.Request{Space: integration.Space, Key: integration.AKey, Chosen: []string{"a.txt", "gone.txt"}}
	if err := newCommitter(w).Stage(req); err != nil {
		t.Fatalf("stage: %v", err)
	}
	if want := []string{"/w/a a.txt"}; !slices.Equal(w.Stages(), want) {
		t.Fatalf("stages = %q, want %q", w.Stages(), want)
	}
}

func TestStageLeavesOutTheSkippedPathsThatAreStaged(t *testing.T) {
	w := staging("")
	w.Script("/w/a", "b.txt\x00", "diff", "--cached", "--no-renames", "--name-only", "-z")
	w.Script("/w/a", "", "diff", "--cached", "--diff-filter=U", "--quiet")
	req := commit.Request{Space: integration.Space, Key: integration.AKey, Skipped: []string{"b.txt", "c.txt"}}
	if err := newCommitter(w).Stage(req); err != nil {
		t.Fatalf("stage: %v", err)
	}
	if want := []string{"/w/a  without b.txt"}; !slices.Equal(w.Stages(), want) {
		t.Fatalf("stages = %q, want %q", w.Stages(), want)
	}
}

func TestStageReportsAFailure(t *testing.T) {
	w := staging("")
	w.Fail("stage", integration.ErrBoom)
	req := commit.Request{Space: integration.Space, Key: integration.AKey, Chosen: []string{"a.txt"}}
	if err := newCommitter(w).Stage(req); !errors.Is(err, integration.ErrBoom) {
		t.Fatalf("err = %v, want %v", err, integration.ErrBoom)
	}
}
