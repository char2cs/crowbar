package resolve_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

func TestScopeResolvesTypes(t *testing.T) {
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": `package a:b@1.0.0;
interface i {
  type json = string;
  record entry { value: json, child: handle, parts: tuple<json, list<handle>> }
  variant op { set(option<entry>), none }
  resource handle {
    make: static func() -> handle;
    constructor();
    peek: func(other: borrow<handle>) -> result<json, entry>;
  }
  fetch: func(key: json) -> result<_, op>;
}`})
	iface, _ := contract.Interface("a:b/i@1.0.0")
	byName := map[string]*model.Type{}
	for _, current := range iface.Types {
		byName[current.Name] = current
	}
	json := byName["json"]
	if json.Elem.Kind != model.KindPrimitive || json.Elem.Name != "string" {
		t.Fatalf("alias target = %+v", json.Elem)
	}
	entry := byName["entry"]
	if entry.Fields[0].Type != json {
		t.Fatal("alias reference must point to the alias definition")
	}
	child := entry.Fields[1].Type
	if child.Kind != model.KindOwn || child.Elem != byName["handle"] {
		t.Fatalf("bare resource must resolve to own<handle>, got %+v", child)
	}
	if entry.Fields[2].Type.Elems[0] != json {
		t.Fatal("tuple element not resolved")
	}
	handle := byName["handle"]
	if handle.Methods[1].Result == nil || handle.Methods[1].Result.Kind != model.KindOwn {
		t.Fatalf("constructor result = %+v", handle.Methods[1].Result)
	}
	if handle.Methods[2].Params[0].Type.Kind != model.KindBorrow || handle.Methods[2].Params[0].Type.Elem != handle {
		t.Fatalf("borrow param = %+v", handle.Methods[2].Params[0].Type)
	}
	fetch := iface.Funcs[0]
	fetchResolved := fetch.Params[0].Type == json && fetch.Result.Err == byName["op"]
	if !fetchResolved || fetch.Result.Ok != nil {
		t.Fatalf("free function = %+v", fetch)
	}
	if byName["op"].Cases[0].Payload.Elem != entry || byName["op"].Cases[1].Payload != nil {
		t.Fatalf("variant cases = %+v", byName["op"].Cases)
	}
}
