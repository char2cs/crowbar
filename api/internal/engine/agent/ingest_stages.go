package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type ingestStages struct {
	exiting    intake.Exiting
	watching   intake.Watching
	committing intake.Committing
	hook       deadletter.IngestHook
}

func newIngestStages(
	ports Ports,
	root *stages,
	presence threadport.Presence,
	dirs threadport.Dirs,
) ingestStages {
	turns, exiting, watching, committing := transcript.NewIngest(transcript.Deps{
		Threads:     presence,
		Dirs:        dirs,
		Ledger:      ports.Ledger,
		DeadLetters: ports.LedgerDeadLetters,
		Payloads:    root.transcript.Payloads,
		Naming:      ports.BlobNaming,
		Telemetry:   root.feeds.Telemetry,
		Answers:     root.promptBasics.desk,
		Titles:      threadTitles{thread: root.thread},
		Frames:      root.feeds.Frames,
		Sigils:      root.promptBasics.sigils,
		Refs:        attachmentRefs{paths: ports.Paths, home: ports.Home},
		Prefixes:    root.promptBasics.injections,
		Turns:       runnerTurns{root: root},
		Surface:     runnerSurface{surfaces: root.live.surfaces},
	})
	return ingestStages{
		exiting:    exiting,
		watching:   watching,
		committing: committing,
		hook: deadletter.NewIngestHook(deadletter.IngestHookDeps{
			Runners:     lookup.NewRunners(root.live.table, ports.LedgerOwners, presence),
			Agents:      root.agents,
			Turns:       turns,
			DeadLetters: ports.LedgerDeadLetters,
			Locks:       root.live.locks,
		}),
	}
}
