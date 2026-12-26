package signature_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature"
)

func TestFileRules(t *testing.T) {
	sources := map[string]string{"a.go": "package p\n\nfunc f(a int, b int) {}\n"}
	got := ruletest.FileRuleNumbers(t, signature.FileRules(), sources)
	if want := []int{1}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
