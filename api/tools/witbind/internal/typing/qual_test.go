package typing

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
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
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": fixture.Head + qualWit})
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
