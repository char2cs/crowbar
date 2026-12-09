package snapshot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Views interface {
	View(
		ctx context.Context,
		threadID string,
		fn func(transcript.AliasLedgerState) error,
	) error
}
