package layout_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/layout"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestFileSize(t *testing.T) {
	ruletest.RunFileCases(t, layout.FileSize, []ruletest.Case{
		{Name: "over the ceiling", Files: map[string]string{"big.go": "package p\n" + strings.Repeat("var x = 1\n", 500)}, Want: []string{"big.go:1"}},
		{Name: "at the ceiling", Files: map[string]string{"big.go": "package p\n" + strings.Repeat("var x = 1\n", 499)}},
		{Name: "blank lines do not count", Files: map[string]string{"big.go": "package p\n" + strings.Repeat("\n", 600)}},
		{Name: "tests tree is exempt", Files: map[string]string{"api/tests/big.go": "package p\n" + strings.Repeat("var x = 1\n", 600)}},
		{Name: "test files are exempt", Files: map[string]string{"big_test.go": "package p\n" + strings.Repeat("var x = 1\n", 600)}},
	})
}
