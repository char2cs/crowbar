package parse

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
)

func TestParseWitFileReturnsThePackage(t *testing.T) {
	pkg, err := Parse("f.wit", "package ns:name@1.2.3;")
	if err != nil {
		t.Fatalf("parseWitFile: %v", err)
	}
	if pkg.ID != (ident.PackageID{Namespace: "ns", Name: "name", Version: "1.2.3"}) {
		t.Fatalf("id = %+v", pkg.ID)
	}
}

func TestParseWitFileReportsLexerFailures(t *testing.T) {
	_, err := Parse("f.wit", "package a:b; #")
	if !errors.Is(err, fault.ErrSyntax) {
		t.Fatalf("error = %v, want a syntax error", err)
	}
}
