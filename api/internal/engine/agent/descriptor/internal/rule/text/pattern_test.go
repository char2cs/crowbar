package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
)

func TestPattern_RequiresTheNamedGroupAndACompilableRegex(t *testing.T) {
	testCases := []struct {
		name    string
		pattern string
		wantMsg string
	}{
		{"no name group", `- (\S+)`, "named group"},
		{"does not compile", `(?P<name>[`, "invalid regex"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withCatalog(valid())
			d.Presentation.SlashCatalog.Pipeline.ItemPattern = tc.pattern

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestPattern_AcceptsAWellFormedNamedGroup(t *testing.T) {
	d := withCatalog(valid())
	d.Presentation.SlashCatalog.Pipeline.ItemPattern = `- (?P<name>\S+)`

	require.NoError(t, rule.Apply(d))
}
