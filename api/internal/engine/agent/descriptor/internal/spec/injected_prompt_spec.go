package spec

const (
	InjectedPromptTaskNotification = "task_notification"
	InjectedPromptSubagentResult   = "subagent_result"
)

type InjectedPromptSpec struct {
	Kind      string            `yaml:"kind"`
	Needle    string            `yaml:"needle"`
	Match     *PromptMatch      `yaml:"match"`
	ScopeID   *PromptPattern    `yaml:"scope_id"`
	Status    *PromptPattern    `yaml:"status"`
	Result    *PromptPattern    `yaml:"result"`
	TaskID    *PromptPattern    `yaml:"task_id"`
	StatusMap map[string]string `yaml:"status_map"`
	Items     []TaskPattern     `yaml:"items"`
	Summary   *PromptPattern    `yaml:"summary"`
	Event     *PromptPattern    `yaml:"event"`
}

func KnownInjectedPromptKind(kind string) bool {
	return kind == InjectedPromptTaskNotification || kind == InjectedPromptSubagentResult
}
