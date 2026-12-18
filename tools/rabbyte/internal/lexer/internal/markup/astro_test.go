package markup_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/markup"
)

func TestAstro(t *testing.T) {
	scantest.Run(t, markup.Astro, []scantest.Case{
		{Name: "frontmatter line comment", Src: "---\nconst a = 1 // x\n---\n<p>a</p>\n", Want: []int{2}},
		{Name: "frontmatter block comment", Src: "---\n/* x */\nconst a = 1\n---\n", Want: []int{2}},
		{Name: "markup comment after frontmatter", Src: "---\nconst a = 1\n---\n<!-- x -->\n", Want: []int{4}},
		{Name: "markup without frontmatter", Src: "<p>a</p>\n<!-- x -->\n", Want: []int{2}},
		{Name: "expression block comment", Src: "<p>{/* x */}</p>\n", Want: []int{1}},
		{Name: "expression line comment", Src: "<ul>{items.map((item) => (\n  // x\n  <li>{item}</li>\n))}</ul>\n", Want: []int{2}},
		{Name: "attribute expression comment", Src: "<p on={() => { /* x */ }}>y</p>\n", Want: []int{1}},
		{Name: "apostrophe in markup text", Src: "<p>don't</p>\n<!-- x -->\n", Want: []int{2}},
		{Name: "script and style", Src: "<script>\nconst a = 1 // x\n</script>\n<style>\n/* y */\n</style>\n", Want: []int{2, 5}},
		{Name: "url in expression", Src: "<a href={\"https://x.test\"}>y</a>\n"},
		{Name: "no comments", Src: "---\nconst a = 1\n---\n<p>{a}</p>\n"},
	})
}
