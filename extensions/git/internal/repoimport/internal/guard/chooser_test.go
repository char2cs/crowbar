package guard_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type branchesCase struct {
	name      string
	protected []string
	verified  map[string]bool
	want      []string
}

func (tc branchesCase) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Protected = tc.protected
	w.Verified = tc.verified
	got := guard.NewSelector(w, w, w).Branches(importworld.RepoPath)
	if !slices.Equal(got, tc.want) {
		t.Fatalf("Branches = %v, want %v", got, tc.want)
	}
}

func TestSelectorPrefersTheForgesProtectedBranches(t *testing.T) {
	cases := []branchesCase{
		{name: "forge lists them", protected: []string{"release"}, want: []string{"release"}},
		{name: "falls back to the default branch", verified: map[string]bool{"main": true}, want: []string{"main"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type existsCase struct {
	name     string
	local    bool
	tracking bool
	want     bool
}

func (tc existsCase) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Local["main"] = tc.local
	w.Tracking["main"] = tc.tracking
	got, err := guard.NewSelector(w, w, w).Exists(importworld.RepoPath, "main")
	if err != nil || got != tc.want {
		t.Fatalf("Exists = %v, %v", got, err)
	}
}

func TestSelectorFindsLocalOrTrackingBranches(t *testing.T) {
	cases := []existsCase{
		{name: "local", local: true, want: true},
		{name: "tracking only", tracking: true, want: true},
		{name: "neither"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
