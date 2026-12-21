package order_test

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/order"
)

func TestOrderWitInterfacesWithinPackage(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": `package a:b@1.0.0;
interface top { use mid.{m}; type t = m; }
interface mid { use low.{l}; type m = l; }
interface low { type l = u8; }`})
	var ids []string
	for _, iface := range loaded.Root.Interfaces {
		ids = append(ids, iface.Name)
	}
	if want := []string{"low", "mid", "top"}; !slices.Equal(ids, want) {
		t.Fatalf("interfaces = %v, want %v", ids, want)
	}
}

func TestOrderWitTypeCycle(t *testing.T) {
	loaded := &contract.Contract{}
	iface := &model.Interface{ID: "a:b/i"}
	first := &model.Type{Kind: kind.Alias, Name: "x", Interface: iface}
	second := &model.Type{Kind: kind.Alias, Name: "y", Interface: iface, Elem: first}
	first.Elem = second
	iface.Types = []*model.Type{first, second}
	pkg := &contract.Package{ID: ident.PackageID{Namespace: "a", Name: "b"}, Interfaces: []*model.Interface{iface}}
	loaded.Root = pkg
	loaded.Packages = []*contract.Package{pkg}
	if err := order.Order(loaded); err == nil {
		t.Fatal("expected a cycle error")
	}
}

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
