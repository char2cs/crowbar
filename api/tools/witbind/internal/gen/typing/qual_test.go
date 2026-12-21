package typing

import (
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const qualWit = "interface other { record item { b: u8 } }\ninterface i { use other.{item}; f: func(x: item, y: u8); }"

type qualCase struct {
	name       string
	owner      string
	param      int
	want       string
	foreign    bool
	interfaces map[string]*model.Interface
}

func (tc qualCase) check(t *testing.T) {
	typ := tc.interfaces["i"].Funcs[0].Params[tc.param].Type
	owner := tc.interfaces[tc.owner]
	if got := (Qual{Owner: owner}).Name(Resolve(typ)); tc.param == 0 && got != tc.want {
		t.Fatalf("Name = %q, want %q", got, tc.want)
	}
	if got := IsForeign(Resolve(typ), owner); got != tc.foreign {
		t.Fatalf("IsForeign = %v, want %v", got, tc.foreign)
	}
}

func TestQual(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/a.wit": fixtureHead + qualWit})
	interfaces := map[string]*model.Interface{}
	for _, name := range []string{"i", "other"} {
		iface, _ := contract.Interface("a:b/" + name + "@1.0.0")
		interfaces[name] = iface
	}
	cases := []qualCase{
		{name: "foreign type is qualified", owner: "i", want: "other.Item", foreign: true},
		{name: "own type is bare", owner: "other", want: "Item"},
		{name: "primitive is never foreign", owner: "other", param: 1},
	}
	for _, tc := range cases {
		tc.interfaces = interfaces
		t.Run(tc.name, tc.check)
	}
}

func TestGoPackage(t *testing.T) {
	cases := map[string]string{"fs": "fs", "wall-clock": "wallclock"}
	for name, want := range cases {
		if got := GoPackage(name); got != want {
			t.Fatalf("GoPackage(%q) = %q, want %q", name, got, want)
		}
	}
}

const (
	fixtureHead = "package a:b@1.0.0;\n"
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
		t.Fatalf("load: %v", err)
	}
	return loaded
}

func interfaceOf(
	t *testing.T,
	defs string,
	expr string,
) *model.Interface {
	t.Helper()
	source := fixtureHead + "interface i {\n" + defs + "\nf: func(x: " + expr + ");\n}"
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": source})
	iface, found := loaded.Interface("a:b/i@1.0.0")
	if !found {
		t.Fatal("interface i not found")
	}
	return iface
}

func typeOf(
	t *testing.T,
	defs string,
	expr string,
) *model.Type {
	t.Helper()
	return interfaceOf(t, defs, expr).Funcs[0].Params[0].Type
}
