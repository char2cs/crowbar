package checkout_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type repairCase struct {
	name      string
	kind      checkout.HolderKind
	spaceRoot string
	retry     bool
	detach    bool
}

func (tc repairCase) run(t *testing.T) {
	holder := checkout.Holder{Kind: tc.kind, Path: "/work/app"}
	got := []bool{holder.Retryable(), holder.Detachable(tc.spaceRoot)}
	want := []bool{tc.retry, tc.detach}
	if !slices.Equal(got, want) {
		t.Fatalf("retry, detach = %v, want %v", got, want)
	}
}

func TestRepairOfAHeldBranch(t *testing.T) {
	cases := []repairCase{
		{name: "free", kind: checkout.Free, spaceRoot: "/work", retry: true},
		{name: "managed", kind: checkout.HeldByManaged, spaceRoot: "/work", retry: true},
		{name: "home inside the Space", kind: checkout.HeldByHome, spaceRoot: "/work", detach: true},
		{name: "external inside the Space", kind: checkout.HeldByExternal, spaceRoot: "/work", detach: true},
		{name: "external outside the Space", kind: checkout.HeldByExternal, spaceRoot: "/other"},
		{name: "home outside the Space", kind: checkout.HeldByHome, spaceRoot: "/other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
