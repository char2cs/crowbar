package prompt

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt/expression"

type LiteralSpec struct {
	Match  *expression.Match `yaml:"match"`
	Before string            `yaml:"before"`
	After  string            `yaml:"after"`
}
