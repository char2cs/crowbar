package lexer_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
)

func TestCSS(t *testing.T) {
	Run(t, lexer.CSS, []Case{
		{Name: "block comment", Src: "a {}\n/* x */\nb {}\n", Want: []int{2}},
		{Name: "multiline block counts once", Src: "/* a\nb\nc */\nx {}\n", Want: []int{1}},
		{Name: "two comments", Src: "/* a */ b {} /* c */\n", Want: []int{1, 1}},
		{Name: "double slash is not a comment", Src: "a { background: url(http://x.test/y.png); }\n"},
		{Name: "comment marker in string", Src: "a::before { content: \"/* no */\"; }\n"},
		{Name: "comment marker in single quoted string", Src: "a::before { content: '/* no */'; }\n"},
		{Name: "escaped quote keeps string open", Src: "a::before { content: \"\\\" /* no */\"; }\n"},
		{Name: "empty", Src: ""},
	})
}
