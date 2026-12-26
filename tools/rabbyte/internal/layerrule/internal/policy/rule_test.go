package policy_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/policy"
)

type pair struct {
	name string
	from string
	to   string
	want string
}

func assertPair(
	t *testing.T,
	test pair,
) {
	t.Helper()
	got := policy.Violation(place.Classify(test.from), place.Classify(test.to))
	if test.want == "" && got != "" {
		t.Errorf("got %q want no violation", got)
	}
	if !strings.Contains(got, test.want) {
		t.Errorf("got %q want it to contain %q", got, test.want)
	}
}

func assertPairs(
	t *testing.T,
	pairs []pair,
) {
	t.Helper()
	for _, test := range pairs {
		t.Run(test.name, func(t *testing.T) {
			assertPair(t, test)
		})
	}
}

func TestViolationAllowsParentToImportChild(t *testing.T) {
	assertPairs(t, []pair{
		{name: "engine root to stage", from: "internal/engine/agent", to: "internal/engine/agent/internal/thread"},
		{name: "adapter root to migration", from: "internal/adapter", to: "internal/adapter/migration"},
		{name: "domain root to child", from: "internal/domain", to: "internal/domain/space"},
	})
}
