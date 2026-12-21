package typing

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
)

const genResolveDefs = `
record point { x: u32, y: u32 }
variant shape { dot, circle(u32) }
enum color { red, green }
flags perm { read, write }
type label = string;
type spot = point;
resource handle {}
`

type genResolveCase struct {
	name     string
	expr     string
	goType   string
	key      string
	children int
}

func (tc genResolveCase) check(t *testing.T) {
	iface := fixture.Interface(t, genResolveDefs, tc.expr)
	typ := iface.Funcs[0].Params[0].Type
	if got := GoType(Qual{Owner: iface}, typ); got != tc.goType {
		t.Fatalf("genGoType = %q, want %q", got, tc.goType)
	}
	if got := Key(typ); got != tc.key {
		t.Fatalf("genKey = %q, want %q", got, tc.key)
	}
	if got := len(Children(Resolve(typ))); got != tc.children {
		t.Fatalf("children = %d, want %d", got, tc.children)
	}
}

func TestResolve(t *testing.T) {
	cases := []genResolveCase{
		{name: "primitive", expr: "u64", goType: "uint64", key: "U64"},
		{name: "string alias", expr: "label", goType: "string", key: "String"},
		{name: "record alias", expr: "spot", goType: "Point", key: "IPoint", children: 2},
		{name: "list", expr: "list<u8>", goType: "[]uint8", key: "ListU8", children: 1},
		{name: "option", expr: "option<string>", goType: "*string", key: "OptString", children: 1},
		{name: "result with unit", expr: "result<_, string>", goType: "abi.Result[abi.Unit, string]", key: "ResUnitOrString", children: 1},
		{name: "result both", expr: "result<u8, shape>", goType: "abi.Result[uint8, Shape]", key: "ResU8OrIShape", children: 2},
		{name: "tuple", expr: "tuple<string, u32>", goType: "abi.Tuple2[string, uint32]", key: "Tup2StringU32", children: 2},
		{name: "variant", expr: "shape", goType: "Shape", key: "IShape", children: 1},
		{name: "enum", expr: "color", goType: "Color", key: "IColor"},
		{name: "flags", expr: "perm", goType: "Perm", key: "IPerm"},
		{name: "own", expr: "own<handle>", goType: "Handle", key: "OwnIHandle"},
		{name: "borrow", expr: "borrow<handle>", goType: "Handle", key: "BorrowIHandle"},
		{name: "bare resource is owned", expr: "handle", goType: "Handle", key: "OwnIHandle"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestTypeNameSharedInterface(t *testing.T) {
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": fixture.Head + "interface types { record item { a: u8 } }\ninterface other { record item { b: u8 } }"})
	shared, _ := contract.Interface("a:b/types@1.0.0")
	other, _ := contract.Interface("a:b/other@1.0.0")
	if got := KeyName(shared.Types[0]); got != "Item" {
		t.Fatalf("shared name = %q", got)
	}
	if got := KeyName(other.Types[0]); got != "OtherItem" {
		t.Fatalf("qualified name = %q", got)
	}
}

type genCasesCase struct {
	name string
	expr string
	want []string
}

func (tc genCasesCase) check(t *testing.T) {
	var names []string
	for _, current := range CasesOf(Resolve(fixture.Type(t, genResolveDefs, tc.expr))) {
		names = append(names, current.Name)
	}
	if !slices.Equal(names, tc.want) {
		t.Fatalf("cases = %v, want %v", names, tc.want)
	}
}

func TestCasesOf(t *testing.T) {
	cases := []genCasesCase{
		{name: "option", expr: "option<u8>", want: []string{"none", "some"}},
		{name: "result", expr: "result<u8, u8>", want: []string{"ok", "error"}},
		{name: "variant", expr: "shape", want: []string{"dot", "circle"}},
		{name: "record has none", expr: "point"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
