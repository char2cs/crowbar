package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

type Dispatch interface {
	Event(
		ctx context.Context,
		id extension.ID,
		eventID string,
		name string,
		payload string,
		call contract.ContextCall,
	) error
	Signal(
		ctx context.Context,
		id extension.ID,
		name string,
		target string,
		payload string,
		call contract.ContextCall,
	) error
	Slot(
		ctx context.Context,
		id extension.ID,
		surface string,
		calls []contract.ContextCall,
	) (
		items [][]wittypes.SlotItem,
		err error,
	)
}
