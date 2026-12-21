package function

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
)

type genParamsCase struct {
	name  string
	index int
	count int
	flat  int
}

func (tc genParamsCase) check(t *testing.T) {
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": fixture.Head + genFuncsWit})
	iface, _ := contract.Interface("a:b/i@1.0.0")
	types := ParamTypes(FuncsOf(iface)[tc.index])
	flat := FlatTotal(layout.New(), types)
	if len(types) != tc.count || flat != tc.flat {
		t.Fatalf("types = %d, flat = %d", len(types), flat)
	}
}

func TestParamTypesAndFlatTotal(t *testing.T) {
	cases := []genParamsCase{
		{name: "free without params", index: 0, count: 0, flat: 0},
		{name: "constructor", index: 1, count: 1, flat: 2},
		{name: "static", index: 2, count: 0, flat: 0},
		{name: "method with implicit self", index: 3, count: 2, flat: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
