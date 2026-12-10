package scenario_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestTagValidate(t *testing.T) {
	tests := []struct {
		name    string
		tag     scenario.Tag
		wantErr error
	}{
		{name: "real", tag: scenario.TagReal},
		{name: "unknown", tag: "slow", wantErr: scenario.ErrUnknownTag},
		{name: "unmarked real", tag: "real", wantErr: scenario.ErrUnknownTag},
		{name: "empty", tag: "", wantErr: scenario.ErrUnknownTag},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.tag.Validate(), tc.wantErr)
		})
	}
}

func TestParseTags(t *testing.T) {
	tagged := strings.Replace(validScenario, "variants:", "tags: [\"@real\"]\nvariants:", 1)
	parsed, err := scenario.Parse([]byte(tagged))
	require.NoError(t, err)
	require.Equal(t, []scenario.Tag{scenario.TagReal}, parsed.Tags)

	unknown := strings.Replace(validScenario, "variants:", "tags: [\"@slow\"]\nvariants:", 1)
	_, err = scenario.Parse([]byte(unknown))
	require.ErrorIs(t, err, scenario.ErrUnknownTag)
}

func TestScenarioReal(t *testing.T) {
	tests := []struct {
		name     string
		scenario scenario.Scenario
		want     bool
	}{
		{name: "untagged", scenario: scenario.Scenario{}},
		{name: "tagged real", scenario: scenario.Scenario{Tags: []scenario.Tag{scenario.TagReal}}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.scenario.Real())
		})
	}
}
