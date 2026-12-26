package state_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/state"
)

func TestFileRules(t *testing.T) {
	sources := map[string]string{"a.go": "package p\n\nvar counter = 0\n"}
	got := ruletest.FileRuleNumbers(t, state.FileRules(), sources)
	if want := []int{24}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
