package typed

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
)

func requireTypeable(
	st ledger.State,
	sending submission.Request[*mapping.AliasDescriptor],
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
			pending prompt.Prompt,
		) bool {
			return pending.Delivery != prompt.DeliveryType || pending.RunnerID != sending.Live.ID
		},
	)
	refused := refusedDuringTurn || refusedDuringCompaction
	blocked := moving || elsewhere
	if len(write) == 0 || blocked {
		return submission.ErrNotTypeable
	}
	if refused {
		return submission.ErrNotTypeable
	}
	return nil
}
