package commit_test

import (
	"errors"
	"reflect"
	"testing"

	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
)

type commitCase struct {
	name    string
	key     string
	setup   func(*World)
	refusal string
	failure error
}

func (tc commitCase) run(t *testing.T) {
	w := NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	req := commit.Request{
		Space:   Space,
		Key:     tc.key,
		Chosen:  []string{"a.txt"},
		Staged:  []string{"a.txt", "b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	err := w.Committer().Commit(req)
	switch {
	case tc.refusal != "":
		if !RefusedWith(err, tc.refusal) {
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
	w *World,
) {
	t.Helper()
	if len(w.Commits()) != 0 {
		t.Fatalf("commits = %+v, want none", w.Commits())
	}
}

func requireCommitted(
	t *testing.T,
	w *World,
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
		Staged:  []string{"a.txt", "b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	if !reflect.DeepEqual(w.Commits()[0], want) {
		t.Fatalf("commit = %+v, want %+v", w.Commits()[0], want)
	}
}

func TestCommit(t *testing.T) {
	cases := []commitCase{
		{name: "stages the chosen files and commits in the worktree", key: AKey},
		{
			name:    "a locked worktree conflicts",
			key:     AKey,
			failure: refuse.LockedError{Reason: "workspace locked"},
			setup: func(w *World) {
				w.Edit(AKey, func(f *kind.Folder) { f.Locked = true })
			},
		},
		{name: "an unknown row refuses", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a placeholder has no checkout to commit in", key: HolderKey, refusal: "This row has no branch of its own."},
		{name: "a failed commit is reported", key: AKey, failure: ErrBoom, setup: func(w *World) {
			w.Fail("commit", ErrBoom)
		}},
		{name: "folders that cannot be listed", key: AKey, failure: ErrBoom, setup: func(w *World) {
			w.Fail("list", ErrBoom)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
