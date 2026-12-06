package witbind

import "testing"

func TestOrderWitInterfacesWithinPackage(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/a.wit": `package a:b@1.0.0;
interface top { use mid.{m}; type t = m; }
interface mid { use low.{l}; type m = l; }
interface low { type l = u8; }`})
	var ids []string
	for _, iface := range contract.Root.Interfaces {
		ids = append(ids, iface.Name)
	}
	if want := []string{"low", "mid", "top"}; !equalStrings(ids, want) {
		t.Fatalf("interfaces = %v, want %v", ids, want)
	}
}

func TestOrderWitTypeCycle(t *testing.T) {
	contract := &WitContract{}
	iface := &WitInterface{ID: "a:b/i"}
	first := &WitType{Kind: WitKindAlias, Name: "x", Interface: iface}
	second := &WitType{Kind: WitKindAlias, Name: "y", Interface: iface, Elem: first}
	first.Elem = second
	iface.Types = []*WitType{first, second}
	pkg := &WitPackage{ID: WitPackageID{Namespace: "a", Name: "b"}, Interfaces: []*WitInterface{iface}}
	contract.Root = pkg
	contract.Packages = []*WitPackage{pkg}
	if err := orderWit(contract); err == nil {
		t.Fatal("expected a cycle error")
	}
}
