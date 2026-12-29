package task

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt/expression"
)

const (
	InjectedPromptTaskNotification = "task_notification"
	InjectedPromptSubagentResult   = "subagent_result"
)

type InjectedPromptSpec struct {
	Kind      string              `yaml:"kind"`
	Needle    string              `yaml:"needle"`
	Match     *expression.Match   `yaml:"match"`
	ScopeID   *expression.Pattern `yaml:"scope_id"`
	Status    *expression.Pattern `yaml:"status"`
	Result    *expression.Pattern `yaml:"result"`
	TaskID    *expression.Pattern `yaml:"task_id"`
	StatusMap map[string]string   `yaml:"status_map"`
	Items     []Pattern           `yaml:"items"`
	Summary   *expression.Pattern `yaml:"summary"`
	Event     *expression.Pattern `yaml:"event"`
}

func KnownInjectedPromptKind(kind string) bool {
	return kind == InjectedPromptTaskNotification || kind == InjectedPromptSubagentResult
}
