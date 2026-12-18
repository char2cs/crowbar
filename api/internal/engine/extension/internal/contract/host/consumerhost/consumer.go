package consumerhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Consumer interface {
	Call(
		ctx context.Context,
		iface string,
		function string,
		args string,
	) (
		result runtime.Result[string, runtime.Error],
		err error,
	)
	Available(
		_ context.Context,
		iface string,
	) (
		available bool,
		err error,
	)
	Catalogue(
		_ context.Context,
	) (
		entries []runtime.InteropEntry,
		err error,
	)
}
type consumer struct {
	owner   domain.ExtensionID
	interop interop.Interop
	states  callstate.States
}

func New(
	owner domain.ExtensionID,
	interop interop.Interop,
	states callstate.States,
) Consumer {
	return &consumer{owner: owner, interop: interop, states: states}
}

func (i *consumer) Call(
	ctx context.Context,
	iface string,
	function string,
	args string,
) (
	result runtime.Result[string, runtime.Error],
	err error,
) {
	caller, boundErr := bound.Required(ctx)
	if boundErr != nil {
		return outcome.Failed[string](boundErr), nil
	}
	request := interop.Request{
		Consumer: i.owner,
		Iface:    iface,
		Function: function,
		Args:     args,
		Ordinal:  i.states.NextOrdinal(ctx),
	}
	answered, callErr := i.interop.Call(ctx, caller, bound.Chain(ctx), request)
	return wire.ImportResult(answered, callErr), nil
}

func (i *consumer) Available(
	_ context.Context,
	iface string,
) (
	available bool,
	err error,
) {
	return i.interop.Available(i.owner, iface), nil
}

func (i *consumer) Catalogue(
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
