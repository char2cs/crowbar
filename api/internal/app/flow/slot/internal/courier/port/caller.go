package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Caller interface {
	Slot(
		ctx context.Context,
		extension extension.ID,
		surface string,
		call inquiry.Call,
	) (
		[]wittypes.SlotItem,
		error,
	)
}
