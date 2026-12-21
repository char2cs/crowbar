package migrationhost

import (
	"context"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const outsideMigrate = "handoff is valid only inside migrate"

type Migration struct {
	owner   extension.ID
	handoff *MigrationStore
}

func NewMigration(
	owner extension.ID,
	handoff *MigrationStore,
) *Migration {
	return &Migration{owner: owner, handoff: handoff}
}

func (m *Migration) Handoff(
	ctx context.Context,
) (
	result witabi.Result[[]witabi.Tuple2[string, []uint8], wittypes.Error],
	err error,
) {
	if _, inside := storageport.JournalFor(ctx, m.owner); !inside {
		return witresult.Failed[[]witabi.Tuple2[string, []uint8]](fault.Invalid{Reason: outsideMigrate}), nil
	}
	kept, readErr := m.handoff.Read(ctx, m.owner)
	if readErr != nil {
		return witresult.Failed[[]witabi.Tuple2[string, []uint8]](readErr), nil
	}
	records := make([]witabi.Tuple2[string, []uint8], 0, len(kept))
	for _, key := range slices.Sorted(maps.Keys(kept)) {
		records = append(records, witabi.Tuple2[string, []uint8]{F0: key, F1: kept[key]})
	}
	return witresult.Succeeded(records), nil
}
