package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestVersionRules_ARangeNothingCanPassIsAnError(t *testing.T) {
	cases := map[string]struct {
		yaml string
		path string
	}{
		"min not numeric": {"protocol_version: { min: \"v1\" }\n", "protocol_version.min"},
		"max not numeric": {"protocol_version: { max: \"x\" }\n", "protocol_version.max"},
		"inverted":        {"protocol_version: { min: \"0.160\", max: \"0.156.1\" }\n", "protocol_version"},
		"inverted longer": {"protocol_version: { min: \"1.2.1\", max: \"1.2\" }\n", "protocol_version"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			finding := findingFor(t, conform.Validate(complete(tc.yaml)), "version.range")

			assert.Equal(t, tc.path, finding.Path)
		})
	}
}

func TestVersionRules_AWorkableRangeIsAccepted(t *testing.T) {
	cases := map[string]string{
		"both bounds": "protocol_version: { min: \"0.150\", max: \"0.156.1\" }\n",
		"equal":       "protocol_version: { min: \"1.2\", max: \"1.2.0\" }\n",
		"min only":    "protocol_version: { min: \"1\" }\n",
	}
	for name, yaml := range cases {
		t.Run(name, func(t *testing.T) {
			assert.NotContains(t, rulesOf(conform.Validate(complete(yaml))), "version.range")
		})
	}
}
