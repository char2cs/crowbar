package prompt

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func requireTypeable(
	st ledger.State,
	sending request,
	write []byte,
) error {
	typing, _ := promptType(sending.target.Descriptor)
	_, running := st.RunningTurn()
	compacting, _ := st.Compaction()
	_, moving := st.PendingMove()
	refusedDuringTurn := running && !slices.Contains(typing.AcceptsDuring, mapping.AliasDescriptorDuringTurn)
	refusedDuringCompaction := compacting && !slices.Contains(typing.AcceptsDuring, mapping.AliasDescriptorDuringCompaction)
	elsewhere := slices.ContainsFunc(
		st.PendingPrompts(),
		func(
			pending ledger.Prompt,
		) bool {
			return pending.Delivery != ledger.DeliveryType || pending.RunnerID != sending.live.ID
		},
	)
	refused := refusedDuringTurn || refusedDuringCompaction
	blocked := moving || elsewhere
	if len(write) == 0 || blocked {
		return ErrNotTypeable
	}
	if refused {
		return ErrNotTypeable
	}
	return nil
}
