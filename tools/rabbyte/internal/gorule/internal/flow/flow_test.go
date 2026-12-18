package flow_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/flow"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestFileRules(t *testing.T) {
	sources := map[string]string{"a.go": "package p\n\nfunc f(a int) {\n\tif a > 0 {\n\t} else {\n\t}\n}\n"}
	got := ruletest.FileRuleNumbers(t, flow.FileRules(), sources)
	if want := []int{3}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
