package contract

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type witContractLookupCase struct {
	name  string
	id    string
	world bool
	found bool
}

func (tc witContractLookupCase) check(
	t *testing.T,
	loaded *Contract,
) {
	t.Helper()
	if found := tc.lookup(loaded); found != tc.found {
		t.Fatalf("found = %v, want %v", found, tc.found)
	}
}

func (tc witContractLookupCase) lookup(loaded *Contract) (found bool) {
	if tc.world {
		_, found = loaded.World(tc.id)
		return found
	}
	_, found = loaded.Interface(tc.id)
	return found
}

func fixturePackage(
	id ident.PackageID,
	interfaceName string,
	worldName string,
) (
	pkg *Package,
) {
	pkg = &Package{ID: id}
	pkg.Interfaces = []*model.Interface{{ID: id.Qualify(interfaceName), Name: interfaceName, Package: id}}
	if worldName != "" {
		pkg.Worlds = []*World{{ID: id.Qualify(worldName), Name: worldName, Package: id}}
	}
	return pkg
}

func fixtureContract(t *testing.T) *Contract {
	t.Helper()
	root := fixturePackage(ident.PackageID{Namespace: "a", Name: "b", Version: "1.0.0"}, "i", "w")
	first := fixturePackage(ident.PackageID{Namespace: "c", Name: "d", Version: "1.0.0"}, "shared", "")
	second := fixturePackage(ident.PackageID{Namespace: "c", Name: "d", Version: "2.0.0"}, "shared", "")
	loaded, err := New(root, []*Package{first, second})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return loaded
}

func TestWitContractLookup(t *testing.T) {
	loaded := fixtureContract(t)
	cases := []witContractLookupCase{
		{name: "exact interface", id: "a:b/i@1.0.0", found: true},
		{name: "unversioned interface", id: "a:b/i", found: true},
		{name: "ambiguous unversioned", id: "c:d/shared"},
		{name: "exact among versions", id: "c:d/shared@2.0.0", found: true},
		{name: "unknown", id: "a:b/zzz"},
		{name: "exact world", id: "a:b/w@1.0.0", world: true, found: true},
		{name: "unversioned world", id: "a:b/w", world: true, found: true},
		{name: "unknown world", id: "a:b/i@1.0.0", world: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t, loaded)
		})
	}
}

func TestNewRejectsADuplicateInterface(t *testing.T) {
	id := ident.PackageID{Namespace: "a", Name: "b", Version: "1.0.0"}

	_, err := New(fixturePackage(id, "i", ""), []*Package{fixturePackage(id, "i", "")})

	if err == nil {
		t.Fatal("expected a duplicate error")
	}
}
