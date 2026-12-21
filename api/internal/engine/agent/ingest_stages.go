package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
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
	presence threadLookup,
) ingestStages {
	turns, exiting, watching, committing := transcript.NewIngest(transcript.Deps{
		Threads:     presence,
		Dirs:        presence,
		Ledger:      ports.Ledger,
		DeadLetters: ports.LedgerDeadLetters,
		Payloads:    root.transcript.payloads,
		Naming:      ports.BlobNaming,
		Telemetry:   root.feeds.telemetry,
		Answers:     root.promptBasics.desk,
		Titles:      threadTitles{thread: root.thread},
		Frames:      root.feeds.frames,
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
			Runners:     runnerLookup{live: root.live.table, owners: ports.LedgerOwners, threads: presence},
			Agents:      root.agents,
			Turns:       turns,
			DeadLetters: ports.LedgerDeadLetters,
			Locks:       root.live.locks,
		}),
	}
}
