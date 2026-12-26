package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Dispatch interface {
	Event(
		ctx context.Context,
		id extension.ID,
		eventID string,
		name string,
		payload string,
		call scope.ContextCall,
	) error
	Signal(
		ctx context.Context,
		id extension.ID,
		name string,
		target string,
		payload string,
		call scope.ContextCall,
	) error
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
