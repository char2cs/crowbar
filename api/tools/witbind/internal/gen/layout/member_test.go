package layout

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
)

type genMemberCase struct {
	name    string
	expr    string
	goNames []string
	offsets []int
}

func (tc genMemberCase) check(t *testing.T) {
	defs := "record rec { a: u8, b: string, c: u64 }"
	members := MembersOf(New(), gotype.Resolve(fixtureType(t, defs, tc.expr)))
	var names []string
	var offsets []int
	for _, member := range members {
		names = append(names, member.Go)
		offsets = append(offsets, member.Offset)
	}
	if !slices.Equal(names, tc.goNames) || !equalInts(offsets, tc.offsets) {
		t.Fatalf("names = %v, offsets = %v", names, offsets)
	}
}

func TestGenMembersOf(t *testing.T) {
	cases := []genMemberCase{
		{name: "record", expr: "rec", goNames: []string{"A", "B", "C"}, offsets: []int{0, 4, 16}},
		{name: "tuple", expr: "tuple<u8, u32>", goNames: []string{"F0", "F1"}, offsets: []int{0, 4}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
