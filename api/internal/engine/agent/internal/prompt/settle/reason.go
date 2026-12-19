package settle

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func failureReason(
	cause error,
) string {
	switch {
	case errors.Is(cause, refusal.ErrSessionLost):
		return transcript.LedgerReasonSessionLost
	case errors.Is(cause, fault.ErrStopped):
		return transcript.LedgerReasonStopped
	}
	return transcript.LedgerReasonDeliveryFailed
}
