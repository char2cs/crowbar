package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func TestMoveRules(t *testing.T) {
	deny := shape.ConstraintRule{On: "move", Effect: "deny", Reason: "locked"}
	run := shape.ConstraintRule{On: "move", Effect: "run", Then: "git.reparent"}
	tests := []struct {
		name  string
		pick  func([]shape.ConstraintRule) (shape.ConstraintRule, bool)
		rules []shape.ConstraintRule
		want  shape.ConstraintRule
		found bool
	}{
		{name: "deny among others", pick: rule.DeniedMove, rules: []shape.ConstraintRule{run, deny}, want: deny, found: true},
		{name: "no deny", pick: rule.DeniedMove, rules: []shape.ConstraintRule{run}},
		{name: "run among others", pick: rule.RunMove, rules: []shape.ConstraintRule{deny, run}, want: run, found: true},
		{name: "a file write rule never moves", pick: rule.RunMove, rules: []shape.ConstraintRule{{On: "file-write", Effect: "run"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found := tc.pick(tc.rules)

			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got)
		})
	}
}
