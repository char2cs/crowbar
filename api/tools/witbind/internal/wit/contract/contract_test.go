package contract_test

import (
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

type witContractLookupCase struct {
	name  string
	id    string
	world bool
	found bool
}

func (tc witContractLookupCase) check(
	t *testing.T,
	loaded *contract.Contract,
) {
	t.Helper()
	if found := tc.lookup(loaded); found != tc.found {
		t.Fatalf("found = %v, want %v", found, tc.found)
	}
}

func (tc witContractLookupCase) lookup(loaded *contract.Contract) (found bool) {
	if tc.world {
		_, found = loaded.World(tc.id)
		return found
	}
	_, found = loaded.Interface(tc.id)
	return found
}

func TestWitContractLookup(t *testing.T) {
	loaded := loadFixture(t, map[string]string{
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
			tc.check(t, loaded)
		})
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
