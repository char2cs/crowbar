package discovery_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestSlashCaptures_Probe_ReadsEveryMarkedBlock(t *testing.T) {
	exec := &scriptedExecutor{replies: map[string]string{
		"debug prompt-input": promptJSON(t,
			"<skills_instructions>\n- a: one\n</skills_instructions> noise "+
				"<skills_instructions>\n- b: two\n</skills_instructions>"),
	}}

	got, err := slashProbe(t, descriptorWith(textSectionSpec()), exec)

	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, labelsOfKind(got, model.CatalogItemKindSkill))
}

func TestSlashCaptures_Probe_AnUnclosedBlockIsMalformed(t *testing.T) {
	exec := &scriptedExecutor{replies: map[string]string{
		"debug prompt-input": promptJSON(t, "<skills_instructions>\n- a: one"),
	}}

	_, err := slashProbe(t, descriptorWith(textSectionSpec()), exec)

	assert.ErrorIs(t, err, discovery.ErrCatalogMalformedOutput)
}
