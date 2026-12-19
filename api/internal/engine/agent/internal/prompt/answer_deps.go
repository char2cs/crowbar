package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type AnswerDeps struct {
	Desk    *AnswerDesk
	Records Records
	Runners Runners
	Ledger  port.Ledger
	Agents  port.HookAgents
}
