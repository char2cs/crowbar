package substrate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type TranscriptStages struct {
	Writer   ledgerlock.LockWriter
	Payloads payload.Store
	Turns    chatlog.ReadTurns
}

func NewTranscriptStages(
	ledger ledgerport.Ledger,
	reader ledgerport.Reader,
	blobs blob.Store,
	locks ledgerlock.Locker,
) TranscriptStages {
	return TranscriptStages{
		Writer:   ledgerlock.NewLockWriter(ledger, locks),
		Payloads: payload.NewStore(blobs),
		Turns:    chatlog.NewReadTurns(reader),
	}
}
