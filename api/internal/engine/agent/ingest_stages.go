package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingestrole"
)

type ingestStages struct {
	exiting    ingestrole.Exiting
	watching   ingestrole.Watching
	committing ingestrole.Committing
	hook       deadletter.IngestHook
}

func newIngestStages(
	ports Ports,
	root *stages,
	presence threadLookup,
) ingestStages {
	turns, exiting, watching, committing, _ := ingest.NewIngest(ingest.Deps{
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
		Surface:     runnerSurface{surfaces: root.live.surfaces, telemetry: root.capabilities.telemetry},
		Screens:     providerScreens{descriptors: root.lookup},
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
