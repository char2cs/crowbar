package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/script"
)

func TestJSX(t *testing.T) {
	scantest.Run(t, script.JSX, []scantest.Case{
		{Name: "apostrophe in text", Src: "const a = <p>don't // no</p>\n// yes\n", Want: []int{2}},
		{Name: "url in text", Src: "const a = <p>https://x.test</p> // yes\n", Want: []int{1}},
		{Name: "comment in expression container", Src: "const a = <p>{/* x */}</p>\n", Want: []int{1}},
		{Name: "line comment in expression container", Src: "const a = <p>{\n// x\nb}</p>\n", Want: []int{2}},
		{Name: "nested elements", Src: "const a = <div><p>it's</p><b>// no</b></div>\n// yes\n", Want: []int{2}},
		{Name: "self closing", Src: "const a = <input value=\"it's\" />\n// yes\n", Want: []int{2}},
		{Name: "attribute expression", Src: "const a = <p on={() => { /* x */ }}>y</p>\n", Want: []int{1}},
		{Name: "attribute string with slashes", Src: "const a = <a href=\"//x\">y</a>\n"},
		{Name: "fragment", Src: "const a = <>it's</>\n// yes\n", Want: []int{2}},
		{Name: "multiline text with quote", Src: "const a = (\n  <p>\n    don't\n  </p>\n)\n// yes\n", Want: []int{6}},
		{Name: "return element", Src: "function f() { return <p>don't</p> }\n// yes\n", Want: []int{2}},
		{Name: "comparison is not an element", Src: "const a = b < c // yes\n", Want: []int{1}},
		{Name: "generic call is not an element", Src: "const a = useState<string>('x') // yes\n", Want: []int{1}},
		{Name: "generic arrow with trailing comma", Src: "const f = <T,>(x: T) => x // yes\n", Want: []int{1}},
		{Name: "generic arrow with several parameters", Src: "const f = <T, U>(x: T) => x // yes\n", Want: []int{1}},
		{Name: "generic arrow with constraint", Src: "const f = <T extends X>(x: T) => x // yes\n", Want: []int{1}},
		{Name: "generic arrow with nested constraint", Src: "const f = <T extends Array<string>>(x: T) => x // yes\n", Want: []int{1}},
		{Name: "generic arrow with function constraint", Src: "const f = <T extends () => void>(x: T) => x // yes\n", Want: []int{1}},
		{Name: "element with extends attribute is an element", Src: "const a = <p extends=\"x\">it's</p>\n// yes\n", Want: []int{2}},
		{Name: "template inside expression container", Src: "const a = <p>{`//x`}</p>\n"},
	})
}
