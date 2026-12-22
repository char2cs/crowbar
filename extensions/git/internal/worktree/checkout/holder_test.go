package checkout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type repairCase struct {
	name        string
	kind        checkout.HolderKind
	insideSpace bool
	want        checkout.Repair
}

func (tc repairCase) run(t *testing.T) {
	holder := checkout.Holder{Kind: tc.kind, Path: "/work/app"}
	if got := holder.Repair(tc.insideSpace); got != tc.want {
		t.Fatalf("Repair(%v) = %v, want %v", tc.insideSpace, got, tc.want)
	}
}

func TestRepair(t *testing.T) {
	cases := []repairCase{
		{name: "free", kind: checkout.Free, want: checkout.RepairRetry},
		{name: "managed", kind: checkout.HeldByManaged, insideSpace: true, want: checkout.RepairRetry},
		{name: "home inside the Space", kind: checkout.HeldByHome, insideSpace: true, want: checkout.RepairDetach},
		{name: "external inside the Space", kind: checkout.HeldByExternal, insideSpace: true, want: checkout.RepairDetach},
		{name: "external outside the Space", kind: checkout.HeldByExternal, want: checkout.RepairNone},
		{name: "home outside the Space", kind: checkout.HeldByHome, want: checkout.RepairNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
