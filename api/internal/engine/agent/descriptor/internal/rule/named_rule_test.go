package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
)

func TestAll_EveryRuleIsNamed(t *testing.T) {
	seen := map[string]struct{}{}
	for _, r := range rule.All() {
		require.NotEmpty(t, r.Name())
		_, dup := seen[r.Name()]
		assert.False(t, dup, "rule names must be unique: %s", r.Name())
		seen[r.Name()] = struct{}{}
	}
	assert.NotEmpty(t, seen)
}
