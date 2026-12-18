package swift_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/swift"
)

func TestSwift(t *testing.T) {
	scantest.Run(t, swift.Scan, []scantest.Case{
		{Name: "line comment", Src: "let a = 1\n// x\n", Want: []int{2}},
		{Name: "doc comment", Src: "/// x\nlet a = 1\n", Want: []int{1}},
		{Name: "trailing comment", Src: "let a = 1 // x\n", Want: []int{1}},
		{Name: "block comment", Src: "/* a\nb */\nlet a = 1\n", Want: []int{1}},
		{Name: "nested block comment", Src: "/* a /* b */ c */\nlet a = 1\n", Want: []int{1}},
		{Name: "shebang is allowed", Src: "#!/usr/bin/env swift\nlet a = 1\n"},
		{Name: "tools version directive is allowed", Src: "// swift-tools-version:5.9\nimport PackageDescription\n"},
		{Name: "tools version past the first line", Src: "let a = 1\n// swift-tools-version:5.9\n", Want: []int{2}},
		{Name: "url in string", Src: "let a = \"https://x.test\"\n"},
		{Name: "escaped quote", Src: "let a = \"a\\\" // no\"\n"},
		{Name: "multiline string", Src: "let a = \"\"\"\n// no\n\"\"\"\n// yes\n", Want: []int{4}},
		{Name: "raw string", Src: "let a = #\"// no \" still\"#\n// yes\n", Want: []int{2}},
		{Name: "raw multiline string", Src: "let a = #\"\"\"\n// no\n\"\"\"#\n// yes\n", Want: []int{4}},
		{Name: "interpolation with string", Src: "let a = \"x\\(b(\"//no\")) // no\"\n// yes\n", Want: []int{2}},
		{Name: "comment inside interpolation", Src: "let a = \"x\\(b /* y */)\"\n", Want: []int{1}},
		{Name: "compiler directive", Src: "#if DEBUG\nlet a = 1\n#endif\n"},
		{Name: "no comments", Src: "let a = 1\n"},
	})
}
