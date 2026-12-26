package layout_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/layout"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestOrphanTest(t *testing.T) {
	ruletest.RunPackageCases(t, layout.OrphanTest, []ruletest.Case{
		{Name: "test with source", Files: map[string]string{"a.go": "package p\n", "a_test.go": "package p\n"}},
		{Name: "test without source", Files: map[string]string{"b_test.go": "package p\n"}, Want: []string{"b_test.go:1"}},
		{Name: "bench with source", Files: map[string]string{"a.go": "package p\n", "a_bench_test.go": "package p\n"}},
		{Name: "bench without source", Files: map[string]string{"c_bench_test.go": "package p\n"}, Want: []string{"c_bench_test.go:1"}},
		{Name: "export test", Files: map[string]string{"export_test.go": "package p\n"}},
		{Name: "testmain", Files: map[string]string{"testmain_test.go": "package p\n"}},
		{Name: "integration test", Files: map[string]string{"a.go": "package p\n", "integration_test.go": "package p\n"}, Want: []string{"integration_test.go:1"}},
	})
}
