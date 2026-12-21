package parse

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/lex"
)

type parseWitFileErrorsCase struct {
	name string
	src  string
}

func (tc parseWitFileErrorsCase) check(t *testing.T) {
	_, err := File("f.wit", tc.src)
	if !errors.Is(err, lex.ErrSyntax) {
		t.Fatalf("error = %v, want a syntax error", err)
	}
}

func TestParseFileErrors(t *testing.T) {
	cases := []parseWitFileErrorsCase{
		{name: "missing package", src: "interface i {}"},
		{name: "unknown declaration", src: "package a:b;\nrecord r {}"},
		{name: "unsupported item", src: "package a:b;\ninterface i { future f; }"},
		{name: "missing type", src: "package a:b;\ninterface i { record r { x: } }"},
		{name: "named results", src: "package a:b;\ninterface i { f: func() -> (a: u8); }"},
		{name: "unsupported world item", src: "package a:b;\nworld w { include x; }"},
		{name: "unterminated interface", src: "package a:b;\ninterface i {"},
		{name: "unterminated annotation", src: "package a:b;\n@since(version = 1\ninterface i {}"},
		{name: "missing version", src: "package a:b@;"},
		{name: "lexer failure", src: "package a:b; #"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
