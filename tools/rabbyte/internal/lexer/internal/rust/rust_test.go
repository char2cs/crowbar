package rust_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/rust"
)

func TestRust(t *testing.T) {
	scantest.Run(t, rust.Scan, []scantest.Case{
		{Name: "line comment", Src: "fn a() {}\n// x\n", Want: []int{2}},
		{Name: "doc comment", Src: "/// doc\nfn a() {}\n", Want: []int{1}},
		{Name: "inner doc comment", Src: "//! crate\nfn a() {}\n", Want: []int{1}},
		{Name: "trailing comment", Src: "let a = 1; // x\n", Want: []int{1}},
		{Name: "block comment", Src: "/* a\nb */\nfn a() {}\n", Want: []int{1}},
		{Name: "nested block comment is one", Src: "/* a /* b */ c */\nfn a() {}\n", Want: []int{1}},
		{Name: "code after nested block is clean", Src: "/* a /* b */ c */ let s = \"//\";\n", Want: []int{1}},
		{Name: "url in string", Src: "let u = \"https://x.test\";\n"},
		{Name: "escaped quote in string", Src: "let u = \"a\\\" // no\";\n"},
		{Name: "multiline string", Src: "let u = \"a\n// no\n\";\n"},
		{Name: "raw string", Src: "let u = r#\"a \" // no\"#;\n"},
		{Name: "raw string with two hashes", Src: "let u = r##\"a \"# // no\"##; // yes\n", Want: []int{1}},
		{Name: "plain raw string", Src: "let u = r\"// no\";\n"},
		{Name: "byte raw string", Src: "let u = br#\"// no\"#;\n"},
		{Name: "byte string", Src: "let u = b\"// no\";\n"},
		{Name: "char quote literal", Src: "let q = '\"'; // yes\n", Want: []int{1}},
		{Name: "char slash literal", Src: "let q = '/'; let r = '/'; \n"},
		{Name: "escaped char literal", Src: "let q = '\\''; // yes\n", Want: []int{1}},
		{Name: "unicode escape literal", Src: "let q = '\\u{1F600}'; // yes\n", Want: []int{1}},
		{Name: "lifetime is not a literal", Src: "fn a<'a>(x: &'a str) {} // yes\n", Want: []int{1}},
		{Name: "identifier ending in r before string", Src: "bar\"// no\"; // yes\n", Want: []int{1}},
		{Name: "attribute is not a comment", Src: "#[allow(dead_code, reason = \"x\")]\nfn a() {}\n"},
		{Name: "safety directive is not a comment", Src: "// SAFETY: x\nunsafe {}\n"},
		{Name: "indented safety directive is not a comment", Src: "\t  // SAFETY: x\nunsafe {}\n"},
		{Name: "comment after safety directive is reported", Src: "// SAFETY: x\n// y\nunsafe {}\n", Want: []int{2}},
		{Name: "trailing safety is a comment", Src: "let a = 1; // SAFETY: x\n", Want: []int{1}},
		{Name: "safety without space is a comment", Src: "//SAFETY: x\n", Want: []int{1}},
		{Name: "safety without colon is a comment", Src: "// SAFETY x\n", Want: []int{1}},
		{Name: "lowercase safety is a comment", Src: "// safety: x\n", Want: []int{1}},
		{Name: "safety block is a comment", Src: "/* SAFETY: x */\n", Want: []int{1}},
		{Name: "safety doc comment is a comment", Src: "/// SAFETY: x\n", Want: []int{1}},
		{Name: "no comments", Src: "fn a() {}\n"},
	})
}
