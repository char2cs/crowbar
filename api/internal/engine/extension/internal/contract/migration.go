package contract

import (
	"context"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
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
	result wit.Result[[]wit.Tuple2[string, []uint8], wit.Error],
	err error,
) {
	if _, inside := journalFor(ctx, m.owner); !inside {
		return failed[[]wit.Tuple2[string, []uint8]](model.Invalid{Reason: outsideMigrate}), nil
	}
	kept, readErr := m.handoff.Read(ctx, m.owner)
	if readErr != nil {
		return failed[[]wit.Tuple2[string, []uint8]](readErr), nil
	}
	records := make([]wit.Tuple2[string, []uint8], 0, len(kept))
	for _, key := range slices.Sorted(maps.Keys(kept)) {
		records = append(records, wit.Tuple2[string, []uint8]{F0: key, F1: kept[key]})
	}
	return succeeded(records), nil
}
