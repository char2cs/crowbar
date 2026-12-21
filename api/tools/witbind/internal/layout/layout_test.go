package layout

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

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
	shape Shape
}

func (tc genLayoutCase) check(t *testing.T) {
	layout := New()
	typ := fixture.Type(t, genLayoutDefs, tc.expr)
	if got := layout.Shape(typ); got != tc.shape {
		t.Fatalf("shape = %+v, want %+v", got, tc.shape)
	}
	if got := layout.Shape(typ); got != tc.shape {
		t.Fatalf("cached shape = %+v, want %+v", got, tc.shape)
	}
}

func TestLayoutShapes(t *testing.T) {
	cases := []genLayoutCase{
		{name: "bool", expr: "bool", shape: Shape{Size: 1, Align: 1, Flat: 1}},
		{name: "u16", expr: "u16", shape: Shape{Size: 2, Align: 2, Flat: 1}},
		{name: "u64", expr: "u64", shape: Shape{Size: 8, Align: 8, Flat: 1}},
		{name: "string", expr: "string", shape: Shape{Size: 8, Align: 4, Flat: 2}},
		{name: "list", expr: "list<u64>", shape: Shape{Size: 8, Align: 4, Flat: 2}},
		{name: "record pads to alignment", expr: "pair", shape: Shape{Size: 8, Align: 4, Flat: 2}},
		{name: "tuple", expr: "tuple<u8, u64>", shape: Shape{Size: 16, Align: 8, Flat: 2}},
		{name: "option of u32", expr: "option<u32>", shape: Shape{Size: 8, Align: 4, Flat: 2}},
		{name: "option of string", expr: "option<string>", shape: Shape{Size: 12, Align: 4, Flat: 3}},
		{name: "result with unit sides", expr: "result", shape: Shape{Size: 1, Align: 1, Flat: 1}},
		{name: "result of string or u64", expr: "result<string, u64>", shape: Shape{Size: 16, Align: 8, Flat: 3}},
		{name: "variant joins payloads", expr: "wide", shape: Shape{Size: 16, Align: 8, Flat: 3}},
		{name: "enum", expr: "color", shape: Shape{Size: 1, Align: 1, Flat: 1}},
		{name: "flags", expr: "perm", shape: Shape{Size: 1, Align: 1, Flat: 1}},
		{name: "handle", expr: "own<handle>", shape: Shape{Size: 4, Align: 4, Flat: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestLayoutVariant(t *testing.T) {
	layout := New()
	variant := layout.Variant(fixture.Type(t, genLayoutDefs, "wide"))
	have := [3]int{variant.Disc, variant.PayloadOffset, variant.Joined}
	if have != [3]int{1, 8, 2} {
		t.Fatalf("variant = %+v", variant)
	}
}

func TestLayoutOffsets(t *testing.T) {
	layout := New()
	types := []*model.Type{fixture.Type(t, "", "u8"), fixture.Type(t, "", "u32"), fixture.Type(t, "", "u16")}
	offsets, shape := layout.Offsets(types)
	if !slices.Equal(offsets, []int{0, 4, 8}) {
		t.Fatalf("offsets = %v", offsets)
	}
	if shape != (Shape{Size: 12, Align: 4, Flat: 3}) {
		t.Fatalf("shape = %+v", shape)
	}
}

func TestDiscAndFlagsWidth(t *testing.T) {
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
		if got := DiscWidth(tc.count); got != tc.disc {
			t.Fatalf("genDiscWidth(%d) = %d, want %d", tc.count, got, tc.disc)
		}
		if got := FlagsWidth(tc.count); got != tc.flags {
			t.Fatalf("genFlagsWidth(%d) = %d, want %d", tc.count, got, tc.flags)
		}
	}
}
