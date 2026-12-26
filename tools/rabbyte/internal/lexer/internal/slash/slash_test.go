package slash_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/slash"
)

func scanWithHash(src []byte) []int {
	return slash.Scan(src, "#")
}

func TestScan(t *testing.T) {
	scantest.Run(t, scanWithHash, []scantest.Case{
		{Name: "custom line marker", Src: "a # x\nb\n", Want: []int{1}},
		{Name: "block still works", Src: "/* x */\n", Want: []int{1}},
		{Name: "slashes are not the marker", Src: "a // b\n"},
	})
}

func TestLine(t *testing.T) {
	scantest.Run(t, slash.Line, []scantest.Case{
		{Name: "c: line comment", Src: "int a;\n// x\n", Want: []int{2}},
		{Name: "c: trailing comment", Src: "int a; // x\n", Want: []int{1}},
		{Name: "c: block comment", Src: "/* x\ny */\nint a;\n", Want: []int{1}},
		{Name: "c: url in string", Src: "char *a = \"https://x.test\";\n"},
		{Name: "c: escaped quote in string", Src: "char *a = \"\\\" // no\";\n"},
		{Name: "c: character literal", Src: "char a = '\"'; // yes\n", Want: []int{1}},
		{Name: "c: objective c string", Src: "NSString *a = @\"//no\";\n"},
		{Name: "c: no comments", Src: "int a;\n"},
		{Name: "gomod: indirect marker", Src: "require (\n\texample.com/a v1.0.0 // indirect\n)\n", Want: []int{2}},
		{Name: "gomod: line comment", Src: "module example.com/m\n\n// x\ngo 1.26\n", Want: []int{3}},
		{Name: "gomod: no comments", Src: "module example.com/m\n\ngo 1.26\n"},
		{Name: "wit: line comment", Src: "package a:b@1.0.0;\n// x\ninterface i {}\n", Want: []int{2}},
		{Name: "wit: doc comment", Src: "/// doc\nrecord r {}\n", Want: []int{1}},
		{Name: "wit: block comment", Src: "/* a\nb */\nrecord r {}\n", Want: []int{1}},
		{Name: "wit: trailing comment", Src: "record r {} // x\n", Want: []int{1}},
		{Name: "wit: marker in string", Src: "@since(version = \"//x\")\nrecord r {}\n"},
		{Name: "wit: no comments", Src: "package a:b@1.0.0;\n"},
	})
}

func TestBlock(t *testing.T) {
	scantest.Run(t, slash.Block, []scantest.Case{
		{Name: "css: block comment", Src: "a {}\n/* x */\nb {}\n", Want: []int{2}},
		{Name: "css: multiline block counts once", Src: "/* a\nb\nc */\nx {}\n", Want: []int{1}},
		{Name: "css: two comments", Src: "/* a */ b {} /* c */\n", Want: []int{1, 1}},
		{Name: "css: double slash is not a comment", Src: "a { background: url(http://x.test/y.png); }\n"},
		{Name: "css: comment marker in string", Src: "a::before { content: \"/* no */\"; }\n"},
		{Name: "css: comment marker in single quoted string", Src: "a::before { content: '/* no */'; }\n"},
		{Name: "css: escaped quote keeps string open", Src: "a::before { content: \"\\\" /* no */\"; }\n"},
		{Name: "css: empty", Src: ""},
	})
}
