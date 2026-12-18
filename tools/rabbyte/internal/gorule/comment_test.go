package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestComment(t *testing.T) {
	RunFileCases(t, gorule.Comment, []Case{
		Body("line comment", "// hi\nvar a = 1\n", At(1)),
		Body("block comment", "/* x */\nvar a = 1\n", At(1)),
		Body("trailing comment", "var a = 1 // x\n", At(1)),
		Body("doc comment on exported symbol", "// A is one.\nvar A = 1\n", At(1)),
		Body("nolint is a comment", "//nolint:gosec // reason\nvar a = 1\n", At(1)),
		Body("go directives are allowed", "//go:generate echo\n//go:embed x\n//go:build linux\nvar a = 1\n"),
		Body("directive without separator is a comment", "//go:builder x\n//go:generated\nvar a = 1\n", At(1), At(2)),
		Body("bare directive is allowed", "//go:build\nvar a = 1\n"),
		Body("linkname is a comment", "//go:linkname a b\nvar a = 1\n", At(1)),
		{Name: "cgo preamble before import C is allowed", Files: map[string]string{"c.go": "package p\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\n"}},
		{Name: "comment before another import is a comment", Files: map[string]string{"c.go": "package p\n\n// x\nimport \"os\"\n"}, Want: []string{"c.go:3"}},
		Body("no comments", "var a = 1\n"),
	})
}
