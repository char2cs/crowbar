package canonical

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"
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

	LeavesRunning []string `json:",omitempty"`
	OwesTurn      bool     `json:",omitempty"`
	PaysTurn      bool     `json:",omitempty"`

	Choice *choice.Prompt

	Plan []plan.Step

	Step *plan.StepEvent

	Shells []ShellEvent

	Tasks *subagent.TaskReport

	Raw map[string]any
}
