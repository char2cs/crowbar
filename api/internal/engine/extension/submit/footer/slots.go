package footer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Slots interface {
	Slot(
		ctx context.Context,
		id extension.ID,
		surface string,
		calls []scope.ContextCall,
	) (
		items [][]wittypes.SlotItem,
		err error,
	)
}
