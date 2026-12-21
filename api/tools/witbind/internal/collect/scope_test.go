package collect

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
)

const genScopeWit = `
interface types { record item { id: u8 } }
interface other { use types.{item}; get: func() -> item; }
interface plain { ping: func(); }
interface guest { use types.{item}; run: func(x: item); }
world w { import other; import plain; export guest; }
`

func TestNewScope(t *testing.T) {
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": fixture.Head + genScopeWit})
	scope, err := NewScope(contract, fixture.TestWorld)
	if err != nil {
		t.Fatalf("newGenScope: %v", err)
	}
	var imports, exports []string
	for _, iface := range scope.Imports {
		imports = append(imports, iface.Name)
	}
	for _, iface := range scope.Exports {
		exports = append(exports, iface.Name)
	}
	if !slices.Equal(imports, []string{"types", "other", "plain"}) {
		t.Fatalf("imports = %v", imports)
	}
	if !slices.Equal(exports, []string{"guest"}) {
		t.Fatalf("exports = %v", exports)
	}
	if len(scope.All()) != 4 {
		t.Fatalf("all = %d interfaces", len(scope.All()))
	}
}

func TestNewScopeRejectsUnknownWorld(t *testing.T) {
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": fixture.Head + genScopeWit})
	if _, err := NewScope(contract, "a:b/missing"); err == nil {
		t.Fatal("unknown world must fail")
	}
}
