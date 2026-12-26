package yaml_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/yaml"
)

func TestYAML(t *testing.T) {
	scantest.Run(t, yaml.Scan, []scantest.Case{
		{Name: "comment line", Src: "a: 1\n# x\nb: 2\n", Want: []int{2}},
		{Name: "trailing comment", Src: "a: 1 # x\n", Want: []int{1}},
		{Name: "indented comment", Src: "a:\n  # x\n  b: 1\n", Want: []int{2}},
		{Name: "hash in double quotes", Src: "a: \"x # no\"\n"},
		{Name: "hash in single quotes", Src: "a: 'x # no'\n"},
		{Name: "doubled single quote", Src: "a: 'it''s # no'\n"},
		{Name: "hash inside a scalar", Src: "a: b#c\n"},
		{Name: "url fragment", Src: "a: https://x.test/#a\n"},
		{Name: "apostrophe in plain scalar", Src: "a: don't # yes\n", Want: []int{1}},
		{Name: "quoted flow sequence", Src: "a: ['x # no', \"y # no\"] # yes\n", Want: []int{1}},
		{Name: "list item", Src: "- 'x # no'\n- y # yes\n", Want: []int{2}},
		{Name: "comment inside run block", Src: "run: |\n  echo a\n  # x\n", Want: []int{3}},
		{Name: "multi-line double quoted scalar", Src: "a: \"x\n  # no\n  y\" # yes\n", Want: []int{3}},
		{Name: "multi-line single quoted scalar", Src: "a: 'x\n  # no\n  y'\nb: 1 # yes\n", Want: []int{4}},
		{Name: "escaped quote in multi-line scalar", Src: "a: \"x \\\"\n  # no\"\n"},
		{Name: "quote inside a plain scalar", Src: "run: echo \"hi # yes\nb: 1\n", Want: []int{1}},
		{Name: "quoted key", Src: "\"a # no\": 1 # yes\n", Want: []int{1}},
		{Name: "comment after a block scalar quote", Src: "run: |\n  \"x\n  # y\nb: \"z\"\n", Want: []int{3}},
		{Name: "block scalar header comment", Src: "run: | # x\n  echo a\n", Want: []int{1}},
		{Name: "block scalar folded with indicators", Src: "run: >-2\n  echo a\n  # x\nb: 1 # y\n", Want: []int{3, 4}},
		{Name: "hash inside a block scalar line", Src: "run: |\n  echo ${x#y} 'a # b'\nb: 1\n"},
		{Name: "interpreter line inside a block scalar", Src: "run: |\n  #!/bin/sh\n  echo a\n"},
		{Name: "block scalar ends at a shallower line", Src: "a:\n  run: |\n    echo a\n  # x\n  b: 1\n", Want: []int{4}},
		{Name: "block scalar in a list item", Src: "- run: |\n    echo a\n    # x\n  shell: bash # y\n", Want: []int{3, 4}},
		{Name: "block scalar as a list item value", Src: "- |\n  # x\n", Want: []int{2}},
		{Name: "blank lines inside a block scalar", Src: "run: |\n  echo a\n\n  # x\n", Want: []int{4}},
		{Name: "pipe inside a plain scalar is not a block", Src: "a: b | c\n# x\n", Want: []int{2}},
		{Name: "no comments", Src: "a: 1\n"},
	})
}
