package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestCatalogCommand_RejectsATemplatedOrForbiddenCommand(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"empty command",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Command = nil },
			"must be fixed non-empty argv",
		},
		{
			"templated command",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Command = []string{"{message}"} },
			"must be fixed argv",
		},
		{
			"command carrying a forbidden flag",
			func(d *spec.Descriptor) {
				d.Spawn.ForbidFlags = []string{"--print"}
				d.Presentation.SlashCatalog.Pipeline.Command = []string{"--print"}
			},
			"forbidden flag",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withCatalog(valid())
			tc.mutate(d)

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
