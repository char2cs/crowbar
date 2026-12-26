package unviewed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func AtRest(
	st ledger.State,
) bool {
	compacting, _ := st.Compaction()
	_, moving := st.PendingMove()
	quiet := !st.Busy() && !compacting && !moving
	return quiet && len(st.PendingPrompts()) == 0 && len(st.LiveShells()) == 0
}
