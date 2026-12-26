package design_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

const store = "type Store interface{ Get() string }\n\n"

func TestExportedImpl(t *testing.T) {
	ruletest.RunPackageCases(t, design.ExportedImpl, []ruletest.Case{
		ruletest.Body("exported struct implementing an exported interface", store+"type Memory struct{}\n\nfunc (m *Memory) Get() string { return \"\" }\n", ruletest.At(3)),
		ruletest.Body("unexported implementation", store+"type memory struct{}\n\nfunc (m *memory) Get() string { return \"\" }\n"),
		ruletest.Body("exported struct without an interface", "type Point struct{ X int }\n\nfunc (p Point) Sum() int { return p.X }\n"),
		ruletest.Body("struct missing a method", "type Store interface{ Get() string; Put() }\n\ntype Memory struct{}\n\nfunc (m *Memory) Get() string { return \"\" }\n"),
		ruletest.Body("interface without methods", "type Any interface{}\n\ntype Memory struct{}\n"),
		ruletest.Body("exported interface alias is not a struct", store+"type Memory interface{ Get() string }\n"),
		{
			Name:  "tests tree struct is ignored",
			Files: map[string]string{"api/tests/a.go": "package p\n\n" + store + "type Fake struct{}\n\nfunc (f Fake) Get() string { return \"\" }\n"},
		},
		{
			Name:  "test file struct is ignored",
			Files: map[string]string{"a.go": "package p\n\n" + store, "a_test.go": "package p\n\ntype Fake struct{}\n\nfunc (f Fake) Get() string { return \"\" }\n"},
		},
	})
}
