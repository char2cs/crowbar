package settler

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

func failureReason(
	cause error,
) string {
	var neverStarted *supplier.NotStarted
	switch {
	case errors.As(cause, &neverStarted):
		return prompt.ReasonNotStarted
	case errors.Is(cause, submission.ErrSessionLost):
		return prompt.ReasonSessionLost
	case errors.Is(cause, record.ErrStopped):
		return prompt.ReasonStopped
	}
	return prompt.ReasonDeliveryFailed
}
