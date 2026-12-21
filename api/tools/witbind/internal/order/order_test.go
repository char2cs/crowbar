package order_test

import (
	"slices"
	"testing"

	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/order"
)

func TestOrderInterfacesWithinPackage(t *testing.T) {
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": `package a:b@1.0.0;
interface top { use mid.{m}; type t = m; }
interface mid { use low.{l}; type m = l; }
interface low { type l = u8; }`})
	var ids []string
	for _, iface := range contract.Root.Interfaces {
		ids = append(ids, iface.Name)
	}
	if want := []string{"low", "mid", "top"}; !slices.Equal(ids, want) {
		t.Fatalf("interfaces = %v, want %v", ids, want)
	}
}

func TestOrderTypeCycle(t *testing.T) {
	contract := &contractpkg.Contract{}
	iface := &model.Interface{ID: "a:b/i"}
	first := &model.Type{Kind: model.KindAlias, Name: "x", Interface: iface}
	second := &model.Type{Kind: model.KindAlias, Name: "y", Interface: iface, Elem: first}
	first.Elem = second
	iface.Types = []*model.Type{first, second}
	pkg := &model.Package{ID: ident.PackageID{Namespace: "a", Name: "b"}, Interfaces: []*model.Interface{iface}}
	contract.Root = pkg
	contract.Packages = []*model.Package{pkg}
	if err := order.Order(contract); err == nil {
		t.Fatal("expected a cycle error")
	}
}
