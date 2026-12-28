package guard

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func TakesWhileWorking(
	st ledger.State,
	d *mapping.AliasDescriptor,
) bool {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return false
	}
	accepts := submit.Type.AcceptsDuring
	busy := st.Busy()
	compacting, _ := st.Compaction()
	refused := busy && !slices.Contains(accepts, mapping.AliasDescriptorDuringTurn)
	if compacting && !slices.Contains(accepts, mapping.AliasDescriptorDuringCompaction) {
		refused = true
	}
	return (busy || compacting) && !refused
}
