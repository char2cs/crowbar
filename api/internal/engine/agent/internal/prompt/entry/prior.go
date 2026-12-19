package entry

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func Prior(
	st transcript.AliasLedgerState,
	requestID string,
	text string,
) (
	prior transcript.AliasLedgerPrompt,
	replay bool,
	err error,
) {
	prior, ok := st.Receipt(requestID)
	if !ok {
		return prior, false, nil
	}
	if prior.Text != text || prior.Status == transcript.LedgerPromptStatusSettled {
		return prior, false, refusal.ErrRequestIDConflict
	}
	return prior, true, nil
}
