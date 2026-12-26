package parse

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
)

func TestParseWitFileTypeExpressions(t *testing.T) {
	src := `package a:b;
interface i {
  resource h;
  f: func(a: list<option<tuple<u8, string>>>, b: borrow<h>) -> result<own<h>, string>;
}`
	pkg, err := Parse("f.wit", src)
	if err != nil {
		t.Fatalf("parseWitFile: %v", err)
	}
	function := pkg.Interfaces[0].Funcs[0]
	list := function.Params[0].Type
	option := list.Elem
	tuple := option.Elem
	nested := list.Kind == kind.List && option.Kind == kind.Option && tuple.Kind == kind.Tuple
	if !nested || len(tuple.Elems) != 2 {
		t.Fatalf("a = %+v", list)
	}
	borrowed := function.Params[1].Type
	if borrowed.Kind != kind.Borrow || borrowed.Elem.Name != "h" {
		t.Fatalf("b = %+v", function.Params[1].Type)
	}
	result := function.Result
	wellFormed := result.Kind == kind.Result && result.Ok.Kind == kind.Own
	if !wellFormed || result.Err.Name != "string" {
		t.Fatalf("result = %+v", result)
	}
}
