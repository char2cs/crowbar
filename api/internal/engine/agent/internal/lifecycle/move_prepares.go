package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type MovePrepares interface {
	PrepareOf(
		move transcript.AliasLedgerMove,
	) string
}
