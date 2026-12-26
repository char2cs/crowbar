package task

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
)

const (
	InjectedPromptTaskNotification = "task_notification"
	InjectedPromptSubagentResult   = "subagent_result"
)

type InjectedPromptSpec struct {
	Kind      string            `yaml:"kind"`
	Needle    string            `yaml:"needle"`
	Match     *prompt.Match     `yaml:"match"`
	ScopeID   *prompt.Pattern   `yaml:"scope_id"`
	Status    *prompt.Pattern   `yaml:"status"`
	Result    *prompt.Pattern   `yaml:"result"`
	TaskID    *prompt.Pattern   `yaml:"task_id"`
	StatusMap map[string]string `yaml:"status_map"`
	Items     []Pattern         `yaml:"items"`
	Summary   *prompt.Pattern   `yaml:"summary"`
	Event     *prompt.Pattern   `yaml:"event"`
}

func KnownInjectedPromptKind(kind string) bool {
	return kind == InjectedPromptTaskNotification || kind == InjectedPromptSubagentResult
}
