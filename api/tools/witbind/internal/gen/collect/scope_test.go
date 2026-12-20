package collect

import (
	"slices"
	"testing"
)

const genScopeWit = `
interface types { record item { id: u8 } }
interface other { use types.{item}; get: func() -> item; }
interface plain { ping: func(); }
interface guest { use types.{item}; run: func(x: item); }
world w { import other; import plain; export guest; }
`

func TestNewGenScope(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + genScopeWit})
	scope, err := NewScope(loaded, genTestWorld)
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

func TestNewGenScopeRejectsUnknownWorld(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + genScopeWit})
	if _, err := NewScope(loaded, "a:b/missing"); err == nil {
		t.Fatal("unknown world must fail")
	}
}
