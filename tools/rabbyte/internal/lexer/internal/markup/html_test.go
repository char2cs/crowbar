package markup_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/markup"
)

func TestHTML(t *testing.T) {
	scantest.Run(t, markup.HTML, []scantest.Case{
		{Name: "comment", Src: "<p>a</p>\n<!-- x -->\n", Want: []int{2}},
		{Name: "multiline comment", Src: "<!--\nx\n-->\n<p>a</p>\n", Want: []int{1}},
		{Name: "comment marker in attribute", Src: "<a title=\"<!-- no -->\">x</a>\n"},
		{Name: "script line comment", Src: "<script>\nconst a = 1 // x\n</script>\n", Want: []int{2}},
		{Name: "script block comment", Src: "<p>a</p>\n<script>\n/* x */\n</script>\n", Want: []int{3}},
		{Name: "script url", Src: "<script>const a = \"https://x.test\"</script>\n"},
		{Name: "style comment", Src: "<style>\na { b: c }\n/* x */\n</style>\n", Want: []int{3}},
		{Name: "markup after script", Src: "<script>a()</script>\n<!-- x -->\n", Want: []int{2}},
		{Name: "closing tag in uppercase", Src: "<SCRIPT>\n// x\n</SCRIPT>\n<!-- y -->\n", Want: []int{2, 4}},
		{Name: "double slash in text", Src: "<p>see https://x.test // no</p>\n"},
		{Name: "no comments", Src: "<p>a</p>\n"},
	})
}
