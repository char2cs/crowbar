package swap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/send"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/staged"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

type Deps struct {
	Holds        *hold.Holds
	Runners      live.Runners
	Phases       live.Phases
	Replacements live.Replacements
	Sender       *send.Sender
	Selector     *staged.Selector
	Reviver      *revive.Reviver
}
