package plan_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
)

func TestNestingParentOf(t *testing.T) {
	nesting := plan.Nesting{
		Base:     map[string]string{"c": "b", "b": "a", "d": "z", "e": "main"},
		Roster:   plan.Roster{ByBranch: map[string]string{"a": "key-a"}},
		Created:  map[string]string{"b": "key-b"},
		Fallback: "key-root",
	}
	tests := []struct {
		branch string
		want   string
	}{
		{branch: "c", want: "key-b"},
		{branch: "b", want: "key-a"},
		{branch: "d", want: "key-root"},
		{branch: "e", want: "key-root"},
	}
	for _, tc := range tests {
		t.Run(tc.branch, func(t *testing.T) {
			if got := nesting.ParentOf(tc.branch); got != tc.want {
				t.Fatalf("ParentOf(%q) = %q, want %q", tc.branch, got, tc.want)
			}
		})
	}
}

func TestAncestorsOf(t *testing.T) {
	tests := []struct {
		name string
		base map[string]string
		stop string
		want []string
	}{
		{name: "chain up to the default branch", base: map[string]string{"c": "b", "b": "a", "a": "main"}, want: []string{"a", "b"}},
		{name: "stops where asked", base: map[string]string{"c": "b", "b": "a", "a": "main"}, stop: "a", want: []string{"b"}},
		{name: "cycle ends the walk", base: map[string]string{"c": "b", "b": "c"}, want: []string{"b"}},
		{name: "no base", base: map[string]string{}, want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := plan.AncestorsOf("c", "main", tc.base, func(branch string) bool { return branch == tc.stop })
			if !slices.Equal(got, tc.want) {
				t.Fatalf("AncestorsOf = %v, want %v", got, tc.want)
			}
		})
	}
}
