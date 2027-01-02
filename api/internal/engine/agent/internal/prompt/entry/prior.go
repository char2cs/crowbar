package entry

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func Prior(
	st ledger.State,
	requestID string,
	text string,
) (
	prior prompt.Prompt,
	replay bool,
	err error,
) {
	prior, ok := st.Receipt(requestID)
	if !ok {
		return prior, false, nil
	}
	if prior.Text != text {
		return prior, false, submission.ErrRequestIDConflict
	}
	if prior.LostItsSession() {
		return prior, false, nil
	}
	if prior.Status == prompt.StatusSettled {
		return prior, false, submission.ErrRequestIDConflict
	}
	return prior, true, nil
}
