package kind_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestTagValidate(t *testing.T) {
	tests := []struct {
		name    string
		tag     kind.Tag
		wantErr error
	}{
		{name: "real", tag: kind.TagReal},
		{name: "unknown", tag: "slow", wantErr: kind.ErrUnknownTag},
		{name: "unmarked real", tag: "real", wantErr: kind.ErrUnknownTag},
		{name: "empty", tag: "", wantErr: kind.ErrUnknownTag},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.tag.Validate(), tc.wantErr)
		})
	}
}

func TestParseTags(t *testing.T) {
	tagged := strings.Replace(validScenario(t), "variants:", "tags: [\"@real\"]\nvariants:", 1)
	parsed, err := scenario.Parse([]byte(tagged))
	require.NoError(t, err)
	require.Equal(t, []kind.Tag{kind.TagReal}, parsed.Tags)

	unknown := strings.Replace(validScenario(t), "variants:", "tags: [\"@slow\"]\nvariants:", 1)
	_, err = scenario.Parse([]byte(unknown))
	require.ErrorIs(t, err, kind.ErrUnknownTag)
}

func TestScenarioReal(t *testing.T) {
	tests := []struct {
		name     string
		scenario scenario.Scenario
		want     bool
	}{
		{name: "untagged", scenario: scenario.Scenario{}},
		{name: "tagged real", scenario: scenario.Scenario{Tags: []kind.Tag{kind.TagReal}}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.scenario.Real())
		})
	}
}

func validScenario(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../testdata/valid.yaml")
	require.NoError(t, err)
	return string(data)
}
