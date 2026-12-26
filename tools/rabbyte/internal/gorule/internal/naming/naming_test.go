package naming_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/naming"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestPackageRules(t *testing.T) {
	sources := map[string]string{"a.go": "package util\n"}
	got := ruletest.PackageRuleNumbers(t, naming.PackageRules(), sources)
	if want := []int{22}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
