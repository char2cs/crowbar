package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

func TestCatalogStatic_RejectsBuiltinsAndWorkspaceDirsOutsideTheContract(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"builtin name carrying its slash",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Builtins = []catalog.Builtin{{Name: "/help"}}
			},
			"builtins[0].name",
		},
		{
			"workspace dir climbing out of the workspace",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Workspace = []catalog.WorkspaceDir{{Dir: "../.claude/commands"}}
			},
			"workspace[0].dir",
		},
		{
			"absolute workspace dir",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Workspace = []catalog.WorkspaceDir{{Dir: "/home/x/.claude/commands"}}
			},
			"workspace[0].dir",
		},
		{
			"workspace entry that is a path",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Workspace = []catalog.WorkspaceDir{{Dir: "skills", Entry: "a/SKILL.md"}}
			},
			"workspace[0].entry",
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
