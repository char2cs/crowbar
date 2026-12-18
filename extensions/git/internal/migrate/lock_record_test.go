package migrate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate/internal/fixture/rootfix"
)

func TestRunCarriesLocksAndMergeStrategies(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{name: "locked with no strategy", value: `{"lockOverride":true}`, want: `{"lockOverride":true}`},
		{name: "explicitly unlocked", value: `{"lockOverride":false}`, want: `{"lockOverride":false}`},
		{name: "squash strategy", value: `{"mergeStrategy":"squash"}`, want: `{"mergeStrategy":"squash"}`},
		{name: "default strategy dropped", value: `{"lockOverride":true,"mergeStrategy":"merge"}`, want: `{"lockOverride":true}`},
		{name: "default only is nothing", value: `{"mergeStrategy":"merge"}`},
		{name: "empty record is nothing", value: `{}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireLockCarried(t, tc.value, tc.want)
		})
	}
}

func requireLockCarried(
	t *testing.T,
	value string,
	want string,
) {
	t.Helper()
	r := newRig(t)
	r.provide(entry("locks/"+worktreeKey, value))
	rootfix.RequireEqual(t, r.service.Run(), nil)
	got, found := r.stored("locks/" + worktreeKey)
	rootfix.RequireEqual(t, found, want != "")
	rootfix.RequireEqual(t, got, want)
}

func TestRunKeepsEveryRecordDistinct(t *testing.T) {
	r := newRig(t)
	r.provide(
		entry("locks/"+repoKey, `{"lockOverride":true}`),
		entry("locks/"+worktreeKey, `{"mergeStrategy":"rebase"}`),
	)
	if err := r.service.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	want := []string{"locks/" + repoKey, "locks/" + worktreeKey}
	slices.Sort(want)
	rootfix.RequireEqual(t, strings.Join(r.keys(), ","), strings.Join(want, ","))
}
