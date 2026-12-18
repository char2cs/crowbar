package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type Caller interface {
	Slot(
		ctx context.Context,
		extension domain.ExtensionID,
		surface string,
		call Call,
	) (
		[]wit.SlotItem,
		error,
	)
}
