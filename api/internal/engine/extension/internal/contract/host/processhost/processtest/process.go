package processtest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func NeedsApprovalWire(
	grant string,
) (
	wired runtime.Error,
) {
	return runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: grant}}
}
