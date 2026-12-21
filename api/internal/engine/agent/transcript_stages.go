package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
)

type transcriptStages struct {
	writer   ledgerlock.LockWriter
	payloads payload.Store
	turns    chatlog.ReadTurns
}

func newTranscriptStages(
	ports Ports,
	locks ledgerlock.Locker,
) transcriptStages {
	return transcriptStages{
		writer:   ledgerlock.NewLockWriter(ports.Ledger, locks),
		payloads: payload.NewStore(ports.Blobs),
		turns:    chatlog.NewReadTurns(ports.LedgerReader),
	}
}
