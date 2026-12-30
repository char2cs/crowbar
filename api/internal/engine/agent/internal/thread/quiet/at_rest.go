package quiet

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func AtRest(
	st ledger.State,
) bool {
	compacting, _ := st.Compaction()
	_, moving := st.PendingMove()
	idle := !st.Busy() && !compacting && !moving
	settled := idle && !st.TurnOwed()
	return settled && len(st.PendingPrompts()) == 0 && len(st.LiveShells()) == 0
}
