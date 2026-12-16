package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

type witPackageIDCase struct {
	name      string
	id        WitPackageID
	wantID    string
	wantQuals string
}

func (tc witPackageIDCase) check(t *testing.T) {
	if got := tc.id.String(); got != tc.wantID {
		t.Fatalf("String = %q, want %q", got, tc.wantID)
	}
	if got := tc.id.Qualify("types"); got != tc.wantQuals {
		t.Fatalf("Qualify = %q, want %q", got, tc.wantQuals)
	}
}

func TestWitPackageID(t *testing.T) {
	cases := []witPackageIDCase{
		{
			name:      "versioned",
			id:        WitPackageID{Namespace: "crowbar", Name: "extension", Version: "1.0.0"},
			wantID:    "crowbar:extension@1.0.0",
			wantQuals: "crowbar:extension/types@1.0.0",
		},
		{
			name:      "unversioned",
			id:        WitPackageID{Namespace: "a", Name: "b"},
			wantID:    "a:b",
			wantQuals: "a:b/types",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestExtensionWorldImportsNoApproval(t *testing.T) {
	contract, err := LoadWit(os.DirFS(realContractDir), ".")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	world, found := contract.World("crowbar:extension/extension@1.0.0")
	if !found {
		t.Fatal("extension world not resolved")
	}
	for _, imported := range world.Imports {
		requireNoApproval(t, imported)
	}
}

func requireNoApproval(
	t *testing.T,
	imported *WitInterface,
) {
	t.Helper()
	if mentionsApproval(imported.Name) {
		t.Fatalf("world imports %s, which could approve a grant", imported.ID)
	}
	for _, fn := range imported.Funcs {
		if strings.Contains(fn.Name, "approv") || strings.Contains(fn.Name, "grant") {
			t.Fatalf("%s.%s could approve a grant", imported.ID, fn.Name)
		}
	}
}

func mentionsApproval(
	name string,
) bool {
	return slices.ContainsFunc(approvalWords(), func(word string) bool { return strings.Contains(name, word) })
}

func approvalWords() []string {
	return []string{"approv", "grant", "permission"}
}
