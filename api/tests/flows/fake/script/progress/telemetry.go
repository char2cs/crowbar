package progress

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Telemetry struct {
	Context      map[string]any `yaml:"context"`
	InputTokens  int            `yaml:"input_tokens"`
	OutputTokens int            `yaml:"output_tokens"`
	Cost         map[string]any `yaml:"cost"`
	Model        map[string]any `yaml:"model"`
	RateLimits   map[string]any `yaml:"rate_limits"`
}

func (t Telemetry) Validate() error {
	return contract.RequireNonNegative("input_tokens", t.InputTokens)
}
