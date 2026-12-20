package gotype

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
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
	typ := fixtureType(t, genResolveDefs, tc.expr)
	if got := GoType(typ); got != tc.goType {
		t.Fatalf("genGoType = %q, want %q", got, tc.goType)
	}
	if got := Key(typ); got != tc.key {
		t.Fatalf("genKey = %q, want %q", got, tc.key)
	}
	if got := len(Children(Resolve(typ))); got != tc.children {
		t.Fatalf("children = %d, want %d", got, tc.children)
	}
}

func TestGenResolve(t *testing.T) {
	cases := []genResolveCase{
		{name: "primitive", expr: "u64", goType: "uint64", key: "U64"},
		{name: "string alias", expr: "label", goType: "string", key: "String"},
		{name: "record alias", expr: "spot", goType: "IPoint", key: "IPoint", children: 2},
		{name: "list", expr: "list<u8>", goType: "[]uint8", key: "ListU8", children: 1},
		{name: "option", expr: "option<string>", goType: "*string", key: "OptString", children: 1},
		{name: "result with unit", expr: "result<_, string>", goType: "Result[Unit, string]", key: "ResUnitOrString", children: 1},
		{name: "result both", expr: "result<u8, shape>", goType: "Result[uint8, IShape]", key: "ResU8OrIShape", children: 2},
		{name: "tuple", expr: "tuple<string, u32>", goType: "Tuple2[string, uint32]", key: "Tup2StringU32", children: 2},
		{name: "variant", expr: "shape", goType: "IShape", key: "IShape", children: 1},
		{name: "enum", expr: "color", goType: "IColor", key: "IColor"},
		{name: "flags", expr: "perm", goType: "IPerm", key: "IPerm"},
		{name: "own", expr: "own<handle>", goType: "IHandle", key: "OwnIHandle"},
		{name: "borrow", expr: "borrow<handle>", goType: "IHandle", key: "BorrowIHandle"},
		{name: "bare resource is owned", expr: "handle", goType: "IHandle", key: "OwnIHandle"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestGenTypeNameSharedInterface(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + "interface types { record item { a: u8 } }\ninterface other { record item { b: u8 } }"})
	shared, _ := loaded.Interface("a:b/types@1.0.0")
	other, _ := loaded.Interface("a:b/other@1.0.0")
	if got := TypeName(shared.Types[0]); got != "Item" {
		t.Fatalf("shared name = %q", got)
	}
	if got := TypeName(other.Types[0]); got != "OtherItem" {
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
	for _, current := range CasesOf(Resolve(fixtureType(t, genResolveDefs, tc.expr))) {
		names = append(names, current.Name)
	}
	if !slices.Equal(names, tc.want) {
		t.Fatalf("cases = %v, want %v", names, tc.want)
	}
}

func TestGenCasesOf(t *testing.T) {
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
