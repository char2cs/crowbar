package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/fold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/hookdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
)

type transcriptStages struct {
	writer   hookdep.LockWriter
	payloads *payload.Payloads
	turns    *fold.ReadTurns
}

func newTranscriptStages(
	ports Ports,
	locks hookdep.Locker,
) transcriptStages {
	return transcriptStages{
		writer:   hookdep.NewLockWriter(ports.Ledger, locks),
		payloads: payload.NewPayloads(ports.Blobs),
		turns:    fold.NewReadTurns(ports.LedgerReader),
	}
}
