package rule_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
)

func TestMentions_APlaceholderIsFoundAtAnyDepthOfTheOpeningStep(t *testing.T) {
	deep := map[string]any{"a": []any{map[string]any{"b": map[string]any{"c": "{effort}"}}}}
	require.NoError(t, rule.Apply(dialedSelection(map[string]any{"model": "{model}", "x": deep})))
}
