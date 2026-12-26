package python_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/python"
)

func TestPython(t *testing.T) {
	scantest.Run(t, python.Scan, []scantest.Case{
		{Name: "comment line", Src: "a = 1\n# x\n", Want: []int{2}},
		{Name: "trailing comment", Src: "a = 1  # x\n", Want: []int{1}},
		{Name: "shebang is allowed", Src: "#!/usr/bin/env python3\na = 1\n"},
		{Name: "shebang only on line one", Src: "a = 1\n#!/bin/sh\n", Want: []int{2}},
		{Name: "hash in double quotes", Src: "a = \"# no\"\n"},
		{Name: "hash in single quotes", Src: "a = '# no'\n"},
		{Name: "escaped quote", Src: "a = \"x\\\" # no\"\n"},
		{Name: "triple quoted string", Src: "a = \"\"\"\n# no\n\"\"\"\n# yes\n", Want: []int{4}},
		{Name: "triple single quoted string", Src: "a = '''\n# no\n'''  # yes\n", Want: []int{3}},
		{Name: "quote inside triple quotes", Src: "a = \"\"\"it's \"quoted\" # no\"\"\"\n"},
		{Name: "coding declaration is a comment", Src: "# -*- coding: utf-8 -*-\n", Want: []int{1}},
		{Name: "no comments", Src: "a = 1\n"},
	})
}
