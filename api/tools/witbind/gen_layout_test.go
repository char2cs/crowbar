package witbind

import "testing"

const genLayoutDefs = `
record pair { a: u8, b: u32 }
variant wide { none, big(u64), text(string) }
enum color { red, green }
flags perm { read, write }
resource handle {}
`

type genLayoutCase struct {
	name  string
	expr  string
	shape genShape
}

func (tc genLayoutCase) check(t *testing.T) {
	layout := newGenLayout()
	typ := fixtureType(t, genLayoutDefs, tc.expr)
	if got := layout.shape(typ); got != tc.shape {
		t.Fatalf("shape = %+v, want %+v", got, tc.shape)
	}
	if got := layout.shape(typ); got != tc.shape {
		t.Fatalf("cached shape = %+v, want %+v", got, tc.shape)
	}
}

func TestGenLayoutShapes(t *testing.T) {
	cases := []genLayoutCase{
		{name: "bool", expr: "bool", shape: genShape{Size: 1, Align: 1, Flat: 1}},
		{name: "u16", expr: "u16", shape: genShape{Size: 2, Align: 2, Flat: 1}},
		{name: "u64", expr: "u64", shape: genShape{Size: 8, Align: 8, Flat: 1}},
		{name: "string", expr: "string", shape: genShape{Size: 8, Align: 4, Flat: 2}},
		{name: "list", expr: "list<u64>", shape: genShape{Size: 8, Align: 4, Flat: 2}},
		{name: "record pads to alignment", expr: "pair", shape: genShape{Size: 8, Align: 4, Flat: 2}},
		{name: "tuple", expr: "tuple<u8, u64>", shape: genShape{Size: 16, Align: 8, Flat: 2}},
		{name: "option of u32", expr: "option<u32>", shape: genShape{Size: 8, Align: 4, Flat: 2}},
		{name: "option of string", expr: "option<string>", shape: genShape{Size: 12, Align: 4, Flat: 3}},
		{name: "result with unit sides", expr: "result", shape: genShape{Size: 1, Align: 1, Flat: 1}},
		{name: "result of string or u64", expr: "result<string, u64>", shape: genShape{Size: 16, Align: 8, Flat: 3}},
		{name: "variant joins payloads", expr: "wide", shape: genShape{Size: 16, Align: 8, Flat: 3}},
		{name: "enum", expr: "color", shape: genShape{Size: 1, Align: 1, Flat: 1}},
		{name: "flags", expr: "perm", shape: genShape{Size: 1, Align: 1, Flat: 1}},
		{name: "handle", expr: "own<handle>", shape: genShape{Size: 4, Align: 4, Flat: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestGenLayoutVariant(t *testing.T) {
	layout := newGenLayout()
	variant := layout.variant(fixtureType(t, genLayoutDefs, "wide"))
	have := [3]int{variant.Disc, variant.PayloadOffset, variant.Joined}
	if have != [3]int{1, 8, 2} {
		t.Fatalf("variant = %+v", variant)
	}
}

func TestGenLayoutOffsets(t *testing.T) {
	layout := newGenLayout()
	types := []*WitType{fixtureType(t, "", "u8"), fixtureType(t, "", "u32"), fixtureType(t, "", "u16")}
	offsets, shape := layout.offsets(types)
	if !equalInts(offsets, []int{0, 4, 8}) {
		t.Fatalf("offsets = %v", offsets)
	}
	if shape != (genShape{Size: 12, Align: 4, Flat: 3}) {
		t.Fatalf("shape = %+v", shape)
	}
}

func TestGenDiscAndFlagsWidth(t *testing.T) {
	cases := []struct {
		count int
		disc  int
		flags int
	}{
		{count: 2, disc: 1, flags: 1},
		{count: 9, disc: 1, flags: 2},
		{count: 17, disc: 1, flags: 4},
		{count: 300, disc: 2, flags: 4},
		{count: 70000, disc: 4, flags: 4},
	}
	for _, tc := range cases {
		if got := genDiscWidth(tc.count); got != tc.disc {
			t.Fatalf("genDiscWidth(%d) = %d, want %d", tc.count, got, tc.disc)
		}
		if got := genFlagsWidth(tc.count); got != tc.flags {
			t.Fatalf("genFlagsWidth(%d) = %d, want %d", tc.count, got, tc.flags)
		}
	}
}

func equalInts(
	left []int,
	right []int,
) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
