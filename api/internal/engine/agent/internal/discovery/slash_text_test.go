package discovery_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
)

func runRedactionCase(
	t *testing.T,
	line string,
	want string,
) {
	t.Helper()
	got, err := slashProbe(t, descriptorWith(textSectionSpec()), textSectionReply(t, line))

	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.Equal(t, want, got.Items[0].Description)
}

func TestSlashText_Probe_RedactsAndStripsWhatItPublishes(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{name: "paths are replaced", line: "- tool: runs /Users/me/bin/tool now", want: "runs [path] now"},
		{name: "secrets are replaced", line: "- tool: uses token=abcdef123", want: "uses token=[redacted]"},
		{name: "api keys are replaced", line: "- tool: key sk-abcdefghijkl", want: "key [redacted]"},
		{name: "control characters are stripped", line: "- tool: has\x07bell", want: "hasbell"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runRedactionCase(t, tc.line, tc.want)
		})
	}
}

func TestSlashText_Probe_BoundsADescriptionToItsByteCeiling(t *testing.T) {
	const ceiling = 2 << 10
	got, err := slashProbe(t, descriptorWith(textSectionSpec()),
		textSectionReply(t, "- tool: "+strings.Repeat("a", ceiling*2)))

	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.LessOrEqual(t, len(got.Items[0].Description), ceiling)
}

func TestSlashText_Probe_ReportsItemsAsSkillsWithTheSourceOfTheCatalogue(t *testing.T) {
	got, err := slashProbe(t, descriptorWith(textSectionSpec()), textSectionReply(t, "- tool: does things"))

	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.Equal(t, slash.CatalogItemKindSkill, got.Items[0].Kind)
	assert.Equal(t, "model-visible", got.Items[0].Source)
}
