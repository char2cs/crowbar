package contract_test

import (
	"testing"

	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
)

type witContractLookupCase struct {
	name  string
	id    string
	world bool
	found bool
}

func (tc witContractLookupCase) check(
	t *testing.T,
	contract *contractpkg.Contract,
) {
	t.Helper()
	if found := tc.lookup(contract); found != tc.found {
		t.Fatalf("found = %v, want %v", found, tc.found)
	}
}

func (tc witContractLookupCase) lookup(contract *contractpkg.Contract) (found bool) {
	if tc.world {
		_, found = contract.World(tc.id)
		return found
	}
	_, found = contract.Interface(tc.id)
	return found
}

func TestContractLookup(t *testing.T) {
	contract := fixture.Load(t, map[string]string{
		"pkg/a.wit": `package a:b@1.0.0;
interface i {}
world w {}`,
		"pkg/deps/x1/x.wit": "package c:d@1.0.0;\ninterface shared {}",
		"pkg/deps/x2/x.wit": "package c:d@2.0.0;\ninterface shared {}",
	})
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
			tc.check(t, contract)
		})
	}
}
