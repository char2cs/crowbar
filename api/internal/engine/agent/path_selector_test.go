package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPathSelectors_DelegateToTheMappingWalker(t *testing.T) {
	doc := map[string]any{"a": map[string]any{"b": []any{"x", "y"}}}

	assert.Equal(t, []any{"x", "y"}, agent.SelectPath([]any{doc}, "a.b[]"))
	assert.Equal(t, []any{"x", "y"}, agent.FieldPath(doc, "a.b"))
	assert.Nil(t, agent.FieldPath(doc, "a.missing"))
}
