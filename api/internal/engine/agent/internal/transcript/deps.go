package transcript

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type Deps struct {
	Threads     thread.Presence
	Dirs        thread.Dirs
	Ledger      ledger.Ledger
	DeadLetters deadletter.Store
	Payloads    payload.Store
	Naming      blob.Naming
	Telemetry   telemetry.Store
	Answers     answer.Desk
	Titles      thread.Titles
	Frames      event.FrameSink
	Sigils      prompt.Sigils
	Refs        blob.Refs
	Prefixes    prompt.Prefixes
	Turns       runner.Turns
	Surface     runner.Surface
}
