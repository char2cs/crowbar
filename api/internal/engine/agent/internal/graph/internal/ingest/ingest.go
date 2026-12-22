package ingest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	resumesession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
	deadletterport "github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	eventport "github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	promptport "github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
	telemetryport "github.com/char2cs/crowbar/api/internal/engine/agent/port/telemetry"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type Ingest struct {
	Exiting    intake.Exiting
	Watching   intake.Watching
	Committing intake.Committing
	Hook       deadletter.IngestHook
}

func NewIngest(
	threads threadport.Presence,
	dirs threadport.Dirs,
	history ledgerport.Ledger,
	owners ledgerport.Owners,
	deadLetters deadletterport.Store,
	payloads payload.Store,
	naming blob.Naming,
	telemetry telemetryport.Store,
	answers answerport.Desk,
	rename func(
		ctx context.Context,
		threadID string,
		title string,
		source string,
	) error,
	frames eventport.FrameSink,
	sigils promptport.Sigils,
	prefixes promptport.Prefixes,
	paths env.Paths,
	home string,
	live table.Table[runnerexit.Exit],
	sessions *late.Late[resumesession.ResumeSessions],
	surfaces presence.Surfaces,
	agents port.HookAgents,
	locks ledgerlock.Locker,
) Ingest {
	turns, exiting, watching, committing := transcript.NewIngest(transcript.Deps{
		Threads:     threads,
		Dirs:        dirs,
		Ledger:      history,
		DeadLetters: deadLetters,
		Payloads:    payloads,
		Naming:      naming,
		Telemetry:   telemetry,
		Answers:     answers,
		Titles:      NewThreadTitles(rename),
		Frames:      frames,
		Sigils:      sigils,
		Refs:        NewAttachmentRefs(paths, home),
		Prefixes:    prefixes,
		Turns:       NewRunnerTurns(live, sessions),
		Surface:     NewRunnerSurface(surfaces),
	})
	return Ingest{
		Exiting:    exiting,
		Watching:   watching,
		Committing: committing,
		Hook: deadletter.NewIngestHook(deadletter.IngestHookDeps{
			Runners:     lookup.NewRunners(live, owners, threads),
			Agents:      agents,
			Turns:       turns,
			DeadLetters: deadLetters,
			Locks:       locks,
		}),
	}
}
