package canonical

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/turn"
)

type Event struct {
	Kind      string
	SessionID string
	Message   string

	TurnID string

	TurnStatus string

	Model string

	Effort string

	Reason string

	Tool      *tool.Event
	Subagent  *subagent.Event
	Interrupt *InterruptEvent

	Delta *MessageDelta

	Complete *MessageComplete

	Failure *turn.Failure

	Choice *choice.Prompt

	Plan []plan.Step

	Step *plan.StepEvent

	Shells []ShellEvent

	Tasks *subagent.TaskReport

	Raw map[string]any
}
