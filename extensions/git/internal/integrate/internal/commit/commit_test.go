package commit_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

type commitCase struct {
	name    string
	key     string
	setup   func(*integration.World)
	refusal string
	failure error
}

func (tc commitCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "", "diff", "--cached", "--no-renames", "--diff-filter=D", "--name-only", "-z")
	w.Script("/w/a", "a.txt\x00b.txt\x00", "diff", "--cached", "--no-renames", "--name-only", "-z")
	w.Script("/w/a", "", "diff", "--cached", "--diff-filter=U", "--quiet")
	if tc.setup != nil {
		tc.setup(w)
	}
	req := commit.Request{
		Space:   integration.Space,
		Key:     tc.key,
		Chosen:  []string{"a.txt"},
		Skipped: []string{"b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	err := newCommitter(w).Commit(req)
	switch {
	case tc.refusal != "":
		if !integration.RefusedWith(err, tc.refusal) {
			t.Fatalf("err = %v, want refusal %q", err, tc.refusal)
		}
		requireNoCommit(t, w)
	case tc.failure != nil:
		if !errors.Is(err, tc.failure) {
			t.Fatalf("err = %v, want %v", err, tc.failure)
		}
	default:
		requireCommitted(t, w, err)
	}
}

func requireNoCommit(
	t *testing.T,
	w *integration.World,
) {
	t.Helper()
	if len(w.Commits()) != 0 {
		t.Fatalf("commits = %+v, want none", w.Commits())
	}
}

func requireCommitted(
	t *testing.T,
	w *integration.World,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if len(w.Commits()) != 1 {
		t.Fatalf("commits = %+v, want one", w.Commits())
	}
	want := save.CommitRequest{
		Dir:     "/w/a",
		Chosen:  []string{"a.txt"},
		Leaving: []string{"b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	if !reflect.DeepEqual(w.Commits()[0], want) {
		t.Fatalf("commit = %+v, want %+v", w.Commits()[0], want)
	}
}

func TestCommit(t *testing.T) {
	cases := []commitCase{
		{name: "stages the chosen files and commits in the worktree", key: integration.AKey},
		{
			name:    "a locked worktree conflicts",
			key:     integration.AKey,
			failure: refuse.LockedError{Reason: "workspace locked"},
			setup: func(w *integration.World) {
				w.Edit(integration.AKey, func(f *kind.Folder) { f.Locked = true })
			},
		},
		{name: "an unknown row refuses", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a placeholder has no checkout to commit in", key: integration.HolderKey, refusal: "This row has no branch of its own."},
		{name: "a failed commit is reported", key: integration.AKey, failure: integration.ErrBoom, setup: func(w *integration.World) {
			w.Fail("commit", integration.ErrBoom)
		}},
		{name: "folders that cannot be listed", key: integration.AKey, failure: integration.ErrBoom, setup: func(w *integration.World) {
			w.Fail("list", integration.ErrBoom)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
