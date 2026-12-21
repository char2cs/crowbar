package interop

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witconv"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witinterop "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/interop"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Import struct {
	owner   extension.ID
	interop *Interop
	states  *callstate.CallStates
}

func NewImport(
	owner extension.ID,
	interop *Interop,
	states *callstate.CallStates,
) *Import {
	return &Import{owner: owner, interop: interop, states: states}
}

func (i *Import) Call(
	ctx context.Context,
	iface string,
	function string,
	args string,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	caller, found := bound.Bound(ctx)
	if !found {
		return witresult.Failed[string](fault.Failed{Reason: bound.NoCallContext}), nil
	}
	request := interopport.InteropRequest{
		Consumer: i.owner,
		Iface:    iface,
		Function: function,
		Args:     args,
		Ordinal:  i.states.NextOrdinal(ctx),
	}
	answered, callErr := i.interop.Call(ctx, caller, bound.Chain(ctx), request)
	return witconv.ImportResult(answered, callErr), nil
}

func (i *Import) Available(
	_ context.Context,
	iface string,
) (
	available bool,
	err error,
) {
	return i.interop.Available(i.owner, iface), nil
}

func (i *Import) Catalogue(
	_ context.Context,
) (
	entries []witinterop.Entry,
	err error,
) {
	listed := i.interop.Catalogue()
	entries = make([]witinterop.Entry, 0, len(listed))
	for _, entry := range listed {
		entries = append(entries, witinterop.Entry{
			Iface:     entry.Iface,
			Functions: entry.Functions,
			Events:    entry.Events,
			Provider:  entry.Provider.String(),
			Available: entry.Available,
		})
	}
	return entries, nil
}
