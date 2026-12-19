package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Dispatch interface {
	Event(
		ctx context.Context,
		id domain.ExtensionID,
		eventID string,
		name string,
		payload string,
		call contract.ContextCall,
	) error
	Signal(
		ctx context.Context,
		id domain.ExtensionID,
		name string,
		target string,
		payload string,
		call contract.ContextCall,
	) error
	Slot(
		ctx context.Context,
		id domain.ExtensionID,
		surface string,
		calls []contract.ContextCall,
	) (
		items [][]runtime.SlotItem,
		err error,
	)
}
