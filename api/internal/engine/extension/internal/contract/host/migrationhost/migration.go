package migrationhost

import (
	"context"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/undolog"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const outsideMigrate = "handoff is valid only inside migrate"

type Migration interface {
	Handoff(
		ctx context.Context,
	) (
		result runtime.Result[[]runtime.Tuple2[string, []uint8], runtime.Error],
		err error,
	)
}
type migration struct {
	owner   domain.ExtensionID
	handoff Store
}

func New(
	owner domain.ExtensionID,
	handoff Store,
) Migration {
	return &migration{owner: owner, handoff: handoff}
}

func (m *migration) Handoff(
	ctx context.Context,
) (
	result runtime.Result[[]runtime.Tuple2[string, []uint8], runtime.Error],
	err error,
) {
	if _, inside := undolog.For(ctx, m.owner); !inside {
		return outcome.Failed[[]runtime.Tuple2[string, []uint8]](fault.Invalid{Reason: outsideMigrate}), nil
	}
	kept, readErr := m.handoff.Read(ctx, m.owner)
	if readErr != nil {
		return outcome.Failed[[]runtime.Tuple2[string, []uint8]](readErr), nil
	}
	records := make([]runtime.Tuple2[string, []uint8], 0, len(kept))
	for _, key := range slices.Sorted(maps.Keys(kept)) {
		records = append(records, runtime.Tuple2[string, []uint8]{F0: key, F1: kept[key]})
	}
	return outcome.Succeeded(records), nil
}
