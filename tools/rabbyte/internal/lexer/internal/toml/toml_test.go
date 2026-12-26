package toml_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/toml"
)

func TestTOML(t *testing.T) {
	scantest.Run(t, toml.Scan, []scantest.Case{
		{Name: "comment line", Src: "[a]\n# x\nb = 1\n", Want: []int{2}},
		{Name: "trailing comment", Src: "b = 1 # x\n", Want: []int{1}},
		{Name: "hash in basic string", Src: "b = \"# no\"\n"},
		{Name: "hash in literal string", Src: "b = '# no'\n"},
		{Name: "escaped quote", Src: "b = \"a\\\" # no\"\n"},
		{Name: "multiline basic string", Src: "b = \"\"\"\na # no\n\"\"\"\n# yes\n", Want: []int{4}},
		{Name: "multiline literal string", Src: "b = '''\na # no\n'''\n# yes\n", Want: []int{4}},
		{Name: "url", Src: "b = \"https://x.test/#a\"\n"},
		{Name: "no comments", Src: "[a]\nb = 1\n"},
	})
}
