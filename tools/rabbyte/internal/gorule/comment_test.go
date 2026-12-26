package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestComment(t *testing.T) {
	ruletest.RunFileCases(t, gorule.Comment, []ruletest.Case{
		ruletest.Body("line comment", "// hi\nvar a = 1\n", ruletest.At(1)),
		ruletest.Body("block comment", "/* x */\nvar a = 1\n", ruletest.At(1)),
		ruletest.Body("trailing comment", "var a = 1 // x\n", ruletest.At(1)),
		ruletest.Body("doc comment on exported symbol", "// A is one.\nvar A = 1\n", ruletest.At(1)),
		ruletest.Body("nolint is a comment", "//nolint:gosec // reason\nvar a = 1\n", ruletest.At(1)),
		ruletest.Body("go directives are allowed", "//go:generate echo\n//go:embed x\n//go:build linux\nvar a = 1\n"),
		ruletest.Body("directive without separator is a comment", "//go:builder x\n//go:generated\nvar a = 1\n", ruletest.At(1), ruletest.At(2)),
		ruletest.Body("bare directive is allowed", "//go:build\nvar a = 1\n"),
		ruletest.Body("linkname is a comment", "//go:linkname a b\nvar a = 1\n", ruletest.At(1)),
		{Name: "cgo preamble before import C is allowed", Files: map[string]string{"c.go": "package p\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\n"}},
		{Name: "comment before another import is a comment", Files: map[string]string{"c.go": "package p\n\n// x\nimport \"os\"\n"}, Want: []string{"c.go:3"}},
		ruletest.Body("no comments", "var a = 1\n"),
	})
}
