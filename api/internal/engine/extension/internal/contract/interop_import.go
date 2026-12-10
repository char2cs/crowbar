package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type InteropImport struct {
	owner   domain.ExtensionID
	interop *Interop
	states  *CallStates
}

func NewInteropImport(
	owner domain.ExtensionID,
	interop *Interop,
	states *CallStates,
) *InteropImport {
	return &InteropImport{owner: owner, interop: interop, states: states}
}

func (i *InteropImport) Call(
	ctx context.Context,
	iface string,
	function string,
	args string,
) (
	result runtime.Result[string, runtime.Error],
	err error,
) {
	caller, found := Bound(ctx)
	if !found {
		return failed[string](model.Failed{Reason: noCallContext}), nil
	}
	request := InteropRequest{
		Consumer: i.owner,
		Iface:    iface,
		Function: function,
		Args:     args,
		Ordinal:  i.states.NextOrdinal(ctx),
	}
	answered, callErr := i.interop.Call(ctx, caller, BoundChain(ctx), request)
	return importResult(answered, callErr), nil
}

func (i *InteropImport) Available(
	_ context.Context,
	iface string,
) (
	available bool,
	err error,
) {
	return i.interop.Available(i.owner, iface), nil
}

func (i *InteropImport) Catalogue(
	_ context.Context,
) (
	entries []runtime.InteropEntry,
	err error,
) {
	listed := i.interop.Catalogue()
	entries = make([]runtime.InteropEntry, 0, len(listed))
	for _, entry := range listed {
		entries = append(entries, runtime.InteropEntry{
			Iface:     entry.Iface,
			Functions: entry.Functions,
			Events:    entry.Events,
			Provider:  entry.Provider.String(),
			Available: entry.Available,
		})
	}
	return entries, nil
}
