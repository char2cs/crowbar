package layout_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/layout"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestMissingTest(t *testing.T) {
	ruletest.RunPackageCases(t, layout.MissingTest, []ruletest.Case{
		{Name: "source without test", Files: map[string]string{"a.go": "package p\n\nfunc f() {}\n"}, Want: []string{"a.go:1"}},
		{Name: "source with test", Files: map[string]string{"a.go": "package p\n\nfunc f() {}\n", "a_test.go": "package p\n"}},
		{Name: "types only", Files: map[string]string{"a.go": "package p\n\ntype A struct{}\n"}},
		{Name: "main file", Files: map[string]string{"main.go": "package main\n\nfunc main() {}\n"}},
		{Name: "source under a tests tree", Files: map[string]string{"api/tests/a.go": "package p\n\nfunc f() {}\n"}},
		{Name: "source under a nested tests dir", Files: map[string]string{"api/internal/x/tests/a.go": "package p\n\nfunc f() {}\n"}, Want: []string{"a.go:1"}},
		{Name: "test for another file", Files: map[string]string{"a.go": "package p\n\nfunc f() {}\n", "b_test.go": "package p\n"}, Want: []string{"a.go:1"}},
	})
}
