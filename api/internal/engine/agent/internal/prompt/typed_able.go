package prompt

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func requireTypeable(
	st transcript.AliasLedgerState,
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
			pending transcript.AliasLedgerPrompt,
		) bool {
			return pending.Delivery != transcript.LedgerDeliveryType || pending.RunnerID != sending.live.ID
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
