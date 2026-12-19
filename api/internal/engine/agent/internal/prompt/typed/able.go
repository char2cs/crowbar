package typed

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/composer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func requireTypeable(
	st transcript.AliasLedgerState,
	sending request.Request,
	write []byte,
) error {
	typing, _ := composer.Typing(sending.Target.Descriptor)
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
			return pending.Delivery != transcript.LedgerDeliveryType || pending.RunnerID != sending.Live.ID
		},
	)
	refused := refusedDuringTurn || refusedDuringCompaction
	blocked := moving || elsewhere
	if len(write) == 0 || blocked {
		return refusal.ErrNotTypeable
	}
	if refused {
		return refusal.ErrNotTypeable
	}
	return nil
}
