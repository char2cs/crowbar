package slot

import (
	"context"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Caller interface {
	Slot(
		ctx context.Context,
		extension extension.ID,
		surface string,
		call Call,
	) (
		[]wittypes.SlotItem,
		error,
	)
}
