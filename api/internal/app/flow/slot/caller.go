package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Caller interface {
	Slot(
		ctx context.Context,
		extension extension.ID,
		surface string,
		call Call,
	) (
		[]runtime.SlotItem,
		error,
	)
}
