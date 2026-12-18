package design_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestPackageRules(t *testing.T) {
	sources := map[string]string{"a.go": "package p\n\ntype Store interface{ Get() }\n\ntype Memory struct{ n int }\n\nfunc (m Memory) Get() {}\n"}
	got := ruletest.PackageRuleNumbers(t, design.PackageRules(), sources)
	if want := []int{13}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
