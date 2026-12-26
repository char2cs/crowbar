package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func TestDeniedFileWrite(t *testing.T) {
	deny := shape.ConstraintRule{On: "file-write", Effect: "deny", Reason: "locked"}
	tests := []struct {
		name  string
		rules []shape.ConstraintRule
		want  shape.ConstraintRule
		found bool
	}{
		{name: "no rules"},
		{name: "a move deny is not a write deny", rules: []shape.ConstraintRule{{On: "move", Effect: "deny"}}},
		{name: "a write run is not a deny", rules: []shape.ConstraintRule{{On: "file-write", Effect: "run"}}},
		{name: "found beside other rules", rules: []shape.ConstraintRule{{On: "move", Effect: "run"}, deny}, want: deny, found: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found := rule.DeniedFileWrite(tc.rules)

			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got)
		})
	}
}
