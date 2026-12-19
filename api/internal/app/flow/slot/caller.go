package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Caller interface {
	Slot(
		ctx context.Context,
		extension domain.ExtensionID,
		surface string,
		call Call,
	) (
		[]wittypes.SlotItem,
		error,
	)
}
