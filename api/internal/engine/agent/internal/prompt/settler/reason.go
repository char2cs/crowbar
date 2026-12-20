package settler

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

func failureReason(
	cause error,
) string {
	switch {
	case errors.Is(cause, submission.ErrSessionLost):
		return prompt.ReasonSessionLost
	case errors.Is(cause, record.ErrStopped):
		return prompt.ReasonStopped
	}
	return prompt.ReasonDeliveryFailed
}
