package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/script"
)

func TestScript(t *testing.T) {
	scantest.Run(t, script.Scan, []scantest.Case{
		{Name: "line comment", Src: "const a = 1\n// x\n", Want: []int{2}},
		{Name: "trailing comment", Src: "const a = 1 // x\n", Want: []int{1}},
		{Name: "block comment", Src: "/* a\nb */\nconst a = 1\n", Want: []int{1}},
		{Name: "doc comment", Src: "/** doc */\nexport const a = 1\n", Want: []int{1}},
		{Name: "eslint directive is a comment", Src: "// eslint-disable-next-line x -- why\nconst a = 1\n", Want: []int{1}},
		{Name: "ts directive is a comment", Src: "// @ts-expect-error why\nconst a = 1\n", Want: []int{1}},
		{Name: "triple slash is a comment", Src: "/// <reference types=\"x\" />\n", Want: []int{1}},
		{Name: "jsx comment", Src: "const a = <div>{/* x */}</div>\n", Want: []int{1}},
		{Name: "url in double quotes", Src: "const a = \"https://x.test\"\n"},
		{Name: "url in single quotes", Src: "const a = 'https://x.test'\n"},
		{Name: "escaped quote", Src: "const a = \"a\\\" // no\"\n"},
		{Name: "url in template", Src: "const a = `https://x.test/${b}`\n"},
		{Name: "comment inside template expression", Src: "const a = `x${b /* y */}`\n", Want: []int{1}},
		{Name: "nested template", Src: "const a = `x${c ? `//y` : `z`}w` // yes\n", Want: []int{1}},
		{Name: "template with braces in expression", Src: "const a = `x${{ k: 1 }.k}//n`\n"},
		{Name: "multiline template", Src: "const a = `a\n// no\n`\n"},
		{Name: "regex with escaped slashes", Src: "const a = /https?:\\/\\//\n"},
		{Name: "regex with slash in class", Src: "const a = /[/]\\//g // yes\n", Want: []int{1}},
		{Name: "regex after return", Src: "function f() { return /\\/\\// }\n"},
		{Name: "regex argument", Src: "f(/\\/\\//)\n"},
		{Name: "division after increment", Src: "const a = i++ / 2 // yes\n", Want: []int{1}},
		{Name: "division after decrement", Src: "const a = i-- / 2 // yes\n", Want: []int{1}},
		{Name: "division is not a regex", Src: "const a = b / c // yes\n", Want: []int{1}},
		{Name: "division after paren", Src: "const a = (b) / 2 // yes\n", Want: []int{1}},
		{Name: "division after object literal", Src: "const a = { a: 1 } / 2 // real\n", Want: []int{1}},
		{Name: "division after nested object literal", Src: "f({ a: { b: 1 } } / 2) // real\n", Want: []int{1}},
		{Name: "regex after block", Src: "if (a) { b() }\n/\\/\\//.test(c)\n"},
		{Name: "regex after arrow body block", Src: "const f = () => { return 1 }\n/\\/\\//.test(c)\n"},
		{Name: "regex after arrow", Src: "const f = () => /\\/\\//\n"},
		{Name: "regex after else block", Src: "if (a) { b() } else { c() }\n/\\/\\//.test(c)\n"},
		{Name: "division after return object", Src: "const f = () => { return { a: 1 } / 2 } // real\n", Want: []int{1}},
		{Name: "jsx closing tag", Src: "const a = <p>x</p> // yes\n", Want: []int{1}},
		{Name: "shebang is allowed", Src: "#!/usr/bin/env node\nconst a = 1\n"},
		{Name: "unterminated string ends at the line", Src: "const a = 'don\n// yes\n", Want: []int{2}},
		{Name: "no comments", Src: "export const a = 1\n"},
	})
}
