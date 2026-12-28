package guard

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func (g *guarding) TakesWhileWorking(
	st ledger.State,
	live model.Runner,
	d *mapping.AliasDescriptor,
) bool {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return false
	}
	accepts := submit.Type.AcceptsDuring
	busy := st.Busy() || g.owes(st, live, d)
	compacting, _ := st.Compaction()
	refused := busy && !slices.Contains(accepts, mapping.AliasDescriptorDuringTurn)
	if compacting && !slices.Contains(accepts, mapping.AliasDescriptorDuringCompaction) {
		refused = true
	}
	return (busy || compacting) && !refused
}

func (g *guarding) owes(
	st ledger.State,
	live model.Runner,
	d *mapping.AliasDescriptor,
) bool {
	return len(st.JoinedPrompts()) > 0 && g.deps.AtWork(d, live.TerminalSession)
}
