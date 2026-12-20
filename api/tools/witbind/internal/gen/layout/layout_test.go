package layout

import (
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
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
	geometry := New()
	typ := fixtureType(t, genLayoutDefs, tc.expr)
	if got := geometry.Shape(typ); got != tc.shape {
		t.Fatalf("shape = %+v, want %+v", got, tc.shape)
	}
	if got := geometry.Shape(typ); got != tc.shape {
		t.Fatalf("cached shape = %+v, want %+v", got, tc.shape)
	}
}

func TestGenLayoutShapes(t *testing.T) {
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

func TestGenLayoutVariant(t *testing.T) {
	geometry := New()
	variant := geometry.Variant(fixtureType(t, genLayoutDefs, "wide"))
	have := [3]int{variant.Disc, variant.PayloadOffset, variant.Joined}
	if have != [3]int{1, 8, 2} {
		t.Fatalf("variant = %+v", variant)
	}
}

func TestGenLayoutOffsets(t *testing.T) {
	geometry := New()
	types := []*model.Type{fixtureType(t, "", "u8"), fixtureType(t, "", "u32"), fixtureType(t, "", "u16")}
	offsets, shape := geometry.Offsets(types)
	if !equalInts(offsets, []int{0, 4, 8}) {
		t.Fatalf("offsets = %v", offsets)
	}
	if shape != (Shape{Size: 12, Align: 4, Flat: 3}) {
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
		if got := DiscWidth(tc.count); got != tc.disc {
			t.Fatalf("genDiscWidth(%d) = %d, want %d", tc.count, got, tc.disc)
		}
		if got := FlagsWidth(tc.count); got != tc.flags {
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

const (
	genFixtureHead = "package a:b@1.0.0;\n"
)

func fixtureFS(files map[string]string) (fsys fstest.MapFS) {
	fsys = fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func loadFixture(
	t *testing.T,
	files map[string]string,
) *contract.Contract {
	t.Helper()
	loaded, err := wit.Load(fixtureFS(files), "pkg")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	return loaded
}

func fixtureType(
	t *testing.T,
	defs string,
	expr string,
) *model.Type {
	t.Helper()
	witDir := genFixtureHead + "interface i {\n" + defs + "\nf: func(x: " + expr + ");\n}"
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": witDir})
	iface, found := loaded.Interface("a:b/i@1.0.0")
	if !found {
		t.Fatal("interface i not found")
	}
	return iface.Funcs[0].Params[0].Type
}
