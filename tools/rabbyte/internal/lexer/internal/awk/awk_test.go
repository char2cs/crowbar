package awk_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/awk"
)

func TestAwk(t *testing.T) {
	scantest.Run(t, awk.Scan, []scantest.Case{
		{Name: "comment line", Src: "{ a = 1 }\n# x\n", Want: []int{2}},
		{Name: "trailing comment", Src: "{ a = 1 } # x\n", Want: []int{1}},
		{Name: "shebang is allowed", Src: "#!/usr/bin/awk -f\n{ a = 1 }\n"},
		{Name: "hash in string", Src: "{ print \"# no\" }\n"},
		{Name: "escaped quote in string", Src: "{ print \"a\\\" # no\" }\n"},
		{Name: "hash in regex", Src: "/#/ { n++ } # yes\n", Want: []int{1}},
		{Name: "regex after operator", Src: "{ if ($0 ~ /#x/) n++ }\n"},
		{Name: "regex with slash in class", Src: "$0 ~ /[/]#/ { n++ }\n"},
		{Name: "regex with escaped slash", Src: "/a\\/#/ { n++ }\n"},
		{Name: "division is not a regex", Src: "{ a = b / c # yes\n}\n", Want: []int{1}},
		{Name: "division after paren", Src: "{ a = (b) / 2 / 3 # yes\n}\n", Want: []int{1}},
		{Name: "regex after negation", Src: "!/#/ { n++ }\n"},
		{Name: "no comments", Src: "{ a = 1 }\n"},
	})
}
