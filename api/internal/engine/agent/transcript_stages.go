package agent

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type transcriptStages struct {
	writer   transcript.LockWriter
	payloads *transcript.Payloads
	turns    *transcript.ReadTurns
}

func newTranscriptStages(
	ports Ports,
	locks transcript.Locker,
) transcriptStages {
	return transcriptStages{
		writer:   transcript.NewLockWriter(ports.Ledger, locks),
		payloads: transcript.NewPayloads(ports.Blobs),
		turns:    transcript.NewReadTurns(ports.LedgerReader),
	}
}
