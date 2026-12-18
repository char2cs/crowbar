package discovery_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
)

type mapCase struct {
	name      string
	body      string
	maxItems  int
	label     string
	wantLabel []string
	wantWarn  string
}

func runMapCase(
	t *testing.T,
	tc mapCase,
) {
	t.Helper()
	spec := textSectionSpec()
	spec.Pipeline.Item.Label = tc.label
	spec.MaxItems = tc.maxItems

	got, err := slashProbe(t, descriptorWith(spec), textSectionReply(t, tc.body))

	require.NoError(t, err)
	assert.Equal(t, tc.wantLabel, labelsOfKind(got, slash.CatalogItemKindSkill))
	assert.Contains(t, strings.Join(got.Warnings, "|"), tc.wantWarn)
}

func TestSlashMap_Probe_MapsCandidatesToItems(t *testing.T) {
	tests := []mapCase{
		{
			name:      "identical candidates collapse to one item",
			body:      "- tool: one\n- tool: one",
			label:     "{name}",
			wantLabel: []string{"tool"},
		},
		{
			name:      "distinct candidates keep their order",
			body:      "- alpha: a\n- beta: b",
			label:     "{name}",
			wantLabel: []string{"alpha", "beta"},
		},
		{
			name:      "items beyond the ceiling are dropped with a warning",
			body:      "- alpha: a\n- beta: b\n- gamma: c",
			maxItems:  2,
			label:     "{name}",
			wantLabel: []string{"alpha", "beta"},
			wantWarn:  "truncated",
		},
		{
			name:      "an empty label drops the candidate",
			body:      "- alpha: a",
			label:     "",
			wantLabel: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runMapCase(t, tc)
		})
	}
}

func TestSlashMap_Probe_GivesEveryItemAStableIdentity(t *testing.T) {
	d := descriptorWith(textSectionSpec())
	exec := textSectionReply(t, "- tool: once")

	first, err := slashProbe(t, d, exec)
	require.NoError(t, err)
	second, err := slashProbe(t, d, exec)
	require.NoError(t, err)

	require.Len(t, first.Items, 1)
	require.Len(t, second.Items, 1)
	assert.NotEmpty(t, first.Items[0].ID)
	assert.Equal(t, first.Items[0].ID, second.Items[0].ID)
}
