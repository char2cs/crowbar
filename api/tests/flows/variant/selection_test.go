package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestSettingsSelects(t *testing.T) {
	plain := scenario.Scenario{ID: "UF-THR-01"}
	tagged := scenario.Scenario{ID: "UF-THR-03", Tags: []scenario.Tag{scenario.TagReal}}
	tests := []struct {
		name     string
		settings variant.Settings
		declared scenario.Scenario
		want     bool
	}{
		{name: "no selection takes everything", declared: plain, want: true},
		{name: "listed id", settings: variant.Settings{IDs: []scenario.ID{"UF-THR-01"}}, declared: plain, want: true},
		{name: "unlisted id", settings: variant.Settings{IDs: []scenario.ID{"UF-THR-03"}}, declared: plain},
		{name: "matching tag", settings: variant.Settings{Tags: []scenario.Tag{scenario.TagReal}}, declared: tagged, want: true},
		{name: "missing tag", settings: variant.Settings{Tags: []scenario.Tag{scenario.TagReal}}, declared: plain},
		{name: "id and tag both required", settings: variant.Settings{IDs: []scenario.ID{"UF-THR-01"}, Tags: []scenario.Tag{scenario.TagReal}}, declared: tagged},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.settings.Selects(tc.declared))
		})
	}
}

func TestSettingsSelecting(t *testing.T) {
	tests := []struct {
		name     string
		settings variant.Settings
		want     bool
	}{
		{name: "nothing chosen"},
		{name: "ids chosen", settings: variant.Settings{IDs: []scenario.ID{"UF-THR-01"}}, want: true},
		{name: "tags chosen", settings: variant.Settings{Tags: []scenario.Tag{scenario.TagReal}}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.settings.Selecting())
		})
	}
}
