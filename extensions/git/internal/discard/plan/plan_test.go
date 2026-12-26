package plan_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

func keysOf(folders []tree.Folder) (keys []string) {
	for _, folder := range folders {
		keys = append(keys, folder.Key)
	}
	return keys
}

func rows() []tree.Folder {
	return []tree.Folder{
		{Key: "repo", Kind: tree.KindRepo, Root: "/r"},
		{Key: "a", Kind: tree.KindWorktree, Parent: "repo", Root: "/r"},
		{Key: "b", Kind: tree.KindWorktree, Parent: "a", Root: "/r", Locked: true},
		{Key: "c", Kind: tree.KindWorktree, Parent: "a", Root: "/r"},
		{Key: "u", Kind: tree.KindUser, Parent: "a", Root: "/r"},
		{Key: "other", Kind: tree.KindWorktree, Parent: "x", Root: "/other"},
	}
}

func TestFind(t *testing.T) {
	found, err := plan.Find(rows(), "c")
	if err != nil || found.Key != "c" {
		t.Fatalf("Find = %+v, %v", found, err)
	}
	_, err = plan.Find(rows(), "nope")
	if !errors.As(err, new(fault.NotFoundError)) {
		t.Fatalf("Find error = %v", err)
	}
}

func TestDiscardPlanSplitsDoomedFromSurvivorsChildrenFirst(t *testing.T) {
	got, err := plan.DiscardPlan(rows(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"b", "c", "u", "a"}; !slices.Equal(keysOf(got.Scope), want) {
		t.Fatalf("Scope = %v, want %v", keysOf(got.Scope), want)
	}
	if want := []string{"c", "a"}; !slices.Equal(keysOf(got.Doomed), want) {
		t.Fatalf("Doomed = %v, want %v", keysOf(got.Doomed), want)
	}
	if want := []string{"b"}; !slices.Equal(keysOf(got.Survivors), want) {
		t.Fatalf("Survivors = %v, want %v", keysOf(got.Survivors), want)
	}
}

type discardPlanRefusalsCase struct {
	name    string
	key     string
	wantErr any
}

func (tc discardPlanRefusalsCase) run(t *testing.T) {
	_, err := plan.DiscardPlan(rows(), tc.key)
	if err == nil || !errors.As(err, tc.wantErr) {
		t.Fatalf("DiscardPlan error = %v", err)
	}
}

func TestDiscardPlanRefusals(t *testing.T) {
	tests := []discardPlanRefusalsCase{
		{name: "a repo", key: "repo", wantErr: new(fault.RefusedError)},
		{name: "a locked worktree", key: "b", wantErr: new(fault.RefusedError)},
		{name: "an unknown row", key: "nope", wantErr: new(fault.NotFoundError)},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestRepoPlanCoversEveryMemberOfTheRepoChildrenFirst(t *testing.T) {
	got := plan.RepoPlan(rows(), rows()[0])
	if want := []string{"repo", "b", "c", "a"}; !slices.Equal(keysOf(got.Scope), want) {
		t.Fatalf("Scope = %v, want %v", keysOf(got.Scope), want)
	}
	if want := []string{"b", "c", "a"}; !slices.Equal(keysOf(got.Doomed), want) {
		t.Fatalf("Doomed = %v, want %v", keysOf(got.Doomed), want)
	}
}
