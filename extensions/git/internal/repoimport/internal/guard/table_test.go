package guard_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/rowaction"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
)

const placeholderKey = RepoKey + "/branch:develop"

type heldCase struct {
	name   string
	holder checkout.Holder
	state  record.State
	items  []rowaction.State
}

func (c heldCase) run(t *testing.T) {
	w := NewWorld()
	w.Protected = []string{"develop"}
	w.Local["develop"] = true
	w.Holders["develop"] = c.holder
	w.Repo(t, "")
	stored := w.Get(placeholderKey)
	spec := stored.Spec
	if spec.State != c.state || spec.Path != nil {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.Style.Font != record.FontMono || *spec.Parent != RepoKey {
		t.Fatalf("spec = %+v", spec)
	}
	want := site.Folder{ID: stored.ID, Owner: placeholderKey, Kind: scope.KindPlaceholder}
	if len(w.Locks) != 1 || w.Locks[0] != want {
		t.Fatalf("locks = %v, want %v", w.Locks, want)
	}
	if len(w.CheckedOut) != 0 {
		t.Fatalf("checked out = %v", w.CheckedOut)
	}
	if got := offeredTo(w, stored); !reflect.DeepEqual(got, c.items) {
		t.Fatalf("row actions = %+v, want %+v", got, c.items)
	}
}

type recorded struct {
	items []rowaction.State
}

func (r *recorded) Set(
	_ string,
	items []rowaction.State,
) error {
	r.items = items
	return nil
}

func (r *recorded) Check(
	string,
	scope.Operation,
) error {
	return veto.RefusedError{Operation: scope.Remove}
}

func (r *recorded) Root(string) (
	string,
	error,
) {
	return spaceRoot, nil
}

func (r *recorded) Warn(string) {}

func offeredTo(
	w *World,
	stored store.Entry,
) []rowaction.State {
	row := &recorded{}
	wire.New(rowaction.New(row, row, w, row, row)).Offer(Space, stored)
	return row.items
}

func TestHeldBranchesBecomePlaceholders(t *testing.T) {
	ready := record.State{Phase: record.PhaseReady}
	retry := []rowaction.State{{ID: "git.retry", Enabled: true}}
	tests := []heldCase{
		{
			name:   "held by the main checkout",
			holder: checkout.Holder{Kind: checkout.HeldByHome, Path: RepoPath},
			state:  ready,
			items:  detachOf(RepoPath),
		},
		{
			name:   "held inside the space",
			holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/other"},
			state:  ready,
			items:  detachOf("/work/other"),
		},
		{
			name:   "held outside the space",
			holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/home/u/other"},
			state:  record.State{Phase: record.PhaseFailed, Detail: "held outside this Space"},
			items:  []rowaction.State{},
		},
		{
			name:   "held by another Crowbar worktree",
			holder: checkout.Holder{Kind: checkout.HeldByManaged, Path: "/home/u/.crowbar/x"},
			state: record.State{
				Phase:  record.PhaseFailed,
				Detail: "branch is checked out in another Crowbar workspace",
			},
			items: retry,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func detachOf(path string) []rowaction.State {
	params := map[string]string{"branch": "develop", "checkout": path}
	return []rowaction.State{{ID: "git.detach", Enabled: true, Params: params}}
}
