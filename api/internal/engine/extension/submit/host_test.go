package submit_test

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

var _ submit.Host = (*fakeHost)(nil)

type actionCall struct {
	id     extension.ID
	action string
	origin origin.Origin
	call   contract.ContextCall
	values string
}

type slotCall struct {
	id      extension.ID
	surface string
	calls   []contract.ContextCall
}

type fakeHost struct {
	scopes      map[string]contract.ContextScope
	scopeFail   error
	value       string
	actionFail  error
	items       [][]wittypes.SlotItem
	slotFail    error
	actions     []actionCall
	slots       []slotCall
	scopeLookup []string
}

func (h *fakeHost) CallIn(
	_ context.Context,
	spaceID string,
) (
	call contract.ContextCall,
	err error,
) {
	h.scopeLookup = append(h.scopeLookup, spaceID)
	if h.scopeFail != nil {
		return call, h.scopeFail
	}
	call.ContextScope = h.scopes[spaceID]
	return call, nil
}

func (h *fakeHost) Action(
	_ context.Context,
	id extension.ID,
	action string,
	origin origin.Origin,
	call contract.ContextCall,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	h.actions = append(h.actions, actionCall{id: id, action: action, origin: origin, call: call, values: values})
	return wittypes.ActionResult{Value: h.value}, h.actionFail
}

func (h *fakeHost) Slot(
	_ context.Context,
	id extension.ID,
	surface string,
	calls []contract.ContextCall,
) (
	items [][]wittypes.SlotItem,
	err error,
) {
	h.slots = append(h.slots, slotCall{id: id, surface: surface, calls: calls})
	return h.items, h.slotFail
}

func newHost() *fakeHost {
	return &fakeHost{scopes: map[string]contract.ContextScope{
		"space-1": {SpaceID: "space-1", SpaceRoot: "/spaces/one"},
		"space-2": {SpaceID: "space-2", SpaceRoot: "/spaces/two"},
	}}
}
