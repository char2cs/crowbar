package transcript

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Threads     port.ThreadPresence
	Dirs        port.ThreadDirs
	Ledger      port.Ledger
	DeadLetters port.LedgerDeadLetters
	Payloads    payload.Payloads
	Naming      port.BlobNaming
	Telemetry   port.TelemetryStore
	Answers     port.AnswerDesk
	Titles      port.ThreadTitles
	Frames      port.FrameSink
	Sigils      port.PromptSigils
	Refs        port.AttachmentRefs
	Prefixes    port.InjectedPrefixes
	Turns       port.RunnerTurns
	Surface     port.RunnerSurface
}
