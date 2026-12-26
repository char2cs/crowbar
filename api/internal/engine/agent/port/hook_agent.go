package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/telemetry"
)

type HookAgent struct {
	Parser    hook.Parser
	Telemetry telemetry.Parser
	Answers   answer.Renderer
	Prompts   prompt.Traits
	Turns     prompt.Turn
	Routing   event.Routing
}
