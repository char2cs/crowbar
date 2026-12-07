package model

type CanonicalEvent struct {
	Kind      string
	SessionID string
	Message   string

	TurnID string

	TurnStatus string

	Model string

	Effort string

	Reason string

	Tool      *ToolEvent
	Subagent  *SubagentEvent
	Interrupt *InterruptEvent

	Delta *MessageDelta

	Complete *MessageComplete

	Failure *TurnFailure

	Choice *ChoicePrompt

	Plan []PlanStep

	Step *PlanStepEvent

	Shells []ShellEvent

	Tasks *TaskReport

	Raw map[string]any
}
