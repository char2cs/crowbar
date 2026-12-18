package layout_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/layout"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestFileRules(t *testing.T) {
	sources := map[string]string{"a.go": "package p\n\ntype B struct{}\n"}
	got := ruletest.FileRuleNumbers(t, layout.FileRules(), sources)
	if want := []int{8}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestPackageRules(t *testing.T) {
	sources := map[string]string{"a.go": "package p\n\nfunc F() {}\n"}
	got := ruletest.PackageRuleNumbers(t, layout.PackageRules(), sources)
	if want := []int{42}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
