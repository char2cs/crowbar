package integrate_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type commitCase struct {
	name    string
	key     string
	setup   func(*world)
	refusal string
	failure error
}

func (tc commitCase) run(t *testing.T) {
	w := newWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	req := integrate.CommitRequest{
		Space:   space,
		Key:     tc.key,
		Chosen:  []string{"a.txt"},
		Staged:  []string{"a.txt", "b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	err := w.service().Commit(req)
	switch {
	case tc.refusal != "":
		if !refusedWith(err, tc.refusal) {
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
	w *world,
) {
	if len(w.commits) != 0 {
		t.Fatalf("commits = %+v, want none", w.commits)
	}
}

func requireCommitted(
	t *testing.T,
	w *world,
	err error,
) {
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if len(w.commits) != 1 {
		t.Fatalf("commits = %+v, want one", w.commits)
	}
	want := merge.CommitRequest{
		Dir:     "/w/a",
		Chosen:  []string{"a.txt"},
		Staged:  []string{"a.txt", "b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	if !reflect.DeepEqual(w.commits[0], want) {
		t.Fatalf("commit = %+v, want %+v", w.commits[0], want)
	}
}

func TestCommit(t *testing.T) {
	cases := []commitCase{
		{name: "stages the chosen files and commits in the worktree", key: aKey},
		{
			name:    "a locked worktree conflicts",
			key:     aKey,
			failure: integrate.LockedError{Reason: "workspace locked"},
			setup: func(w *world) {
				w.edit(aKey, func(f *integrate.Folder) { f.Locked = true })
			},
		},
		{name: "an unknown row refuses", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a placeholder has no checkout to commit in", key: holderKey, refusal: "This row has no branch of its own."},
		{name: "a failed commit is reported", key: aKey, failure: errBoom, setup: func(w *world) {
			w.faults["commit"] = errBoom
		}},
		{name: "folders that cannot be listed", key: aKey, failure: errBoom, setup: func(w *world) {
			w.faults["list"] = errBoom
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
