package prompt

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt/expression"

type AtWorkSpec struct {
	Hint      string            `yaml:"hint"`
	Separator string            `yaml:"separator"`
	Activity  *expression.Match `yaml:"activity"`
}
