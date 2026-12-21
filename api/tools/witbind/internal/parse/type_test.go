package parse

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

type parseTypeCase struct {
	name string
	typ  string
	kind model.Kind
}

func (tc parseTypeCase) check(t *testing.T) {
	pkg, err := File("f.wit", "package a:b;\ninterface i { f: func() -> "+tc.typ+"; }")
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	if got := pkg.Interfaces[0].Funcs[0].Result.Kind; got != tc.kind {
		t.Fatalf("kind = %v, want %v", got, tc.kind)
	}
}

func TestParseType(t *testing.T) {
	cases := []parseTypeCase{
		{name: "primitive", typ: "u32", kind: model.KindPrimitive},
		{name: "list", typ: "list<u8>", kind: model.KindList},
		{name: "option", typ: "option<string>", kind: model.KindOption},
		{name: "tuple", typ: "tuple<u8, u16>", kind: model.KindTuple},
		{name: "result", typ: "result<u8, string>", kind: model.KindResult},
		{name: "named", typ: "other", kind: model.KindNamed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
