package shell_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/shell"
)

func TestShell(t *testing.T) {
	scantest.Run(t, shell.Scan, []scantest.Case{
		{Name: "comment line", Src: "echo a\n# x\n", Want: []int{2}},
		{Name: "trailing comment", Src: "echo a # x\n", Want: []int{1}},
		{Name: "shebang is allowed", Src: "#!/usr/bin/env bash\necho a\n"},
		{Name: "shebang only on line one", Src: "echo a\n#!/bin/sh\n", Want: []int{2}},
		{Name: "indented comment in recipe", Src: "all:\n\t# x\n\techo a\n", Want: []int{2}},
		{Name: "hash in double quotes", Src: "echo \"# no\"\n"},
		{Name: "hash in single quotes", Src: "echo '# no'\n"},
		{Name: "multiline quoted string", Src: "echo \"a\n# no\n\"\n"},
		{Name: "escaped hash", Src: "echo \\# no\n"},
		{Name: "hash inside a word", Src: "echo a#b\n"},
		{Name: "argument count", Src: "echo $# ${#a} ${a#x} ${a##x}\n"},
		{Name: "url fragment", Src: "curl http://x.test/#a\n"},
		{Name: "heredoc body is not scanned", Src: "cat <<EOF\n# no\nEOF\n# yes\n", Want: []int{4}},
		{Name: "quoted heredoc delimiter", Src: "cat <<'EOF'\n# no\nEOF\n# yes\n", Want: []int{4}},
		{Name: "tabbed heredoc", Src: "cat <<-EOF\n\t# no\n\tEOF\n# yes\n", Want: []int{4}},
		{Name: "herestring is not a heredoc", Src: "cat <<< x\n# yes\n", Want: []int{2}},
		{Name: "input redirect", Src: "cat < a # yes\n", Want: []int{1}},
		{Name: "comment after semicolon", Src: "a;# x\n", Want: []int{1}},
		{Name: "comment inside substitution in quotes", Src: "echo \"$(\n# x\necho a\n)\"\n", Want: []int{2}},
		{Name: "trailing comment inside substitution in quotes", Src: "echo \"$(echo a # x\n)\"\n", Want: []int{1}},
		{Name: "quote inside substitution", Src: "echo \"$(echo \"a\" # x\n)\" # y\n", Want: []int{1, 2}},
		{Name: "nested parentheses in substitution", Src: "echo \"$(( 1 + (2) )) $(a # x\n)\"\n# y\n", Want: []int{1, 3}},
		{Name: "hash text in quotes after substitution", Src: "echo \"$(a) # no\"\n"},
		{Name: "no comments", Src: "echo a\n"},
	})
}
