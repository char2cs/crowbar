package agent

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type transcriptStages struct {
	locks    *transcript.Locks
	writer   transcript.LockWriter
	payloads *transcript.Payloads
	drafts   *transcript.RowDrafts
}

func newTranscriptStages(
	ports Ports,
) transcriptStages {
	locks := transcript.NewLocks()
	return transcriptStages{
		locks:    locks,
		writer:   transcript.NewLockWriter(ports.Ledger, locks),
		payloads: transcript.NewPayloads(ports.Blobs),
		drafts:   transcript.NewRowDrafts(),
	}
}
