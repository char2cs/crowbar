package prompt

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func requireTypeable(
	st ledger.State,
	sending request,
	typeable bool,
) error {
	typing, _ := promptType(sending.target.Descriptor)
	_, running := st.RunningTurn()
	compacting, _ := st.Compaction()
	_, moving := st.PendingMove()
	refused := running && !slices.Contains(typing.AcceptsDuring, descriptor.DuringTurn) ||
		compacting && !slices.Contains(typing.AcceptsDuring, descriptor.DuringCompaction)
	elsewhere := slices.ContainsFunc(st.PendingPrompts(), func(pending ledger.Prompt) bool {
		return pending.Delivery != ledger.DeliveryType || pending.RunnerID != sending.live.ID
	})
	if !typeable || refused || moving || elsewhere {
		return ErrNotTypeable
	}
	return nil
}
