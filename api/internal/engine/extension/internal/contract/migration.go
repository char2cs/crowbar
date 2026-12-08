package contract

import (
	"context"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const outsideMigrate = "handoff is valid only inside migrate"

type Migration struct {
	owner   domain.ExtensionID
	handoff *MigrationStore
}

func NewMigration(
	owner domain.ExtensionID,
	handoff *MigrationStore,
) *Migration {
	return &Migration{owner: owner, handoff: handoff}
}

func (m *Migration) Handoff(
	ctx context.Context,
) (
	result runtime.Result[[]runtime.Tuple2[string, []uint8], runtime.Error],
	err error,
) {
	if _, inside := journalFor(ctx, m.owner); !inside {
		return failed[[]runtime.Tuple2[string, []uint8]](model.Invalid{Reason: outsideMigrate}), nil
	}
	kept, readErr := m.handoff.Read(ctx, m.owner)
	if readErr != nil {
		return failed[[]runtime.Tuple2[string, []uint8]](readErr), nil
	}
	records := make([]runtime.Tuple2[string, []uint8], 0, len(kept))
	for _, key := range slices.Sorted(maps.Keys(kept)) {
		records = append(records, runtime.Tuple2[string, []uint8]{F0: key, F1: kept[key]})
	}
	return succeeded(records), nil
}
