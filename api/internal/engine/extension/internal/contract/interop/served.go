package interop

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

const (
	reasonNotListed    = "not in manifest"
	reasonArgs         = "args are not JSON"
	reasonProviderDown = "%s crashed"
	reasonFunction     = "function %s of %s"
	grantCheckFailure  = "contract: interop %s: %w"
	versionSeparator   = "@"
)

type served struct {
	directory interopport.InteropDirectory
	grants    interopport.InteropGrants
	providers interopport.InteropProviders
	denied    func(id extension.ID)
}

func newServed(
	directory interopport.InteropDirectory,
	grants interopport.InteropGrants,
	providers interopport.InteropProviders,
	denied func(id extension.ID),
) *served {
	return &served{directory: directory, grants: grants, providers: providers, denied: denied}
}

func (i *served) Call(
	ctx context.Context,
	caller model.Context,
	chain bound.ContextChain,
	request interopport.InteropRequest,
) (
	result string,
	err error,
) {
	provision, err := i.Admit(ctx, request)
	if errors.Is(err, verdict.ErrDenied) {
		i.denied(request.Consumer)
	}
	if err != nil {
		return "", err
	}
	built, consumed, err := serve(caller, request.Consumer, request.Ordinal, chain)
	if err != nil {
		return "", err
	}
	next, err := consumed.Descend(provision.Provider)
	if err != nil {
		return "", err
	}
	result, err = i.providers.Serve(ctx, provision.Provider, interopport.LaneOf(caller.Origin), request.Iface, request.Function, request.Args, built, next)
	return result, providerFailure(provision.Provider, err)
}

func (i *served) Admit(
	ctx context.Context,
	request interopport.InteropRequest,
) (
	provision registry.Provision,
	err error,
) {
	ref, listed := i.usedRef(request.Consumer, request.Iface)
	if !listed {
		return provision, verdict.Denied{Denial: verdict.Refuse(reasonNotListed)}
	}
	if err := i.grants.Check(ctx, request.Consumer, registry.UseCapability(request.Iface)); err != nil {
		return provision, wrapGrant(request.Iface, err)
	}
	provision, err = i.directory.Route(ref)
	if err != nil {
		return provision, err
	}
	index := slices.IndexFunc(provision.Functions, func(held registry.Function) bool {
		return held.Name == request.Function
	})
	if index < 0 {
		return provision, fault.NotFound{What: fmt.Sprintf(reasonFunction, request.Function, request.Iface)}
	}
	return provision, validatePayload(provision.Functions[index], request.Args)
}

func wrapGrant(
	iface string,
	err error,
) (
	wrapped error,
) {
	return fmt.Errorf(grantCheckFailure, iface, err)
}

func providerFailure(
	provider extension.ID,
	err error,
) (
	failure error,
) {
	var crashed *crash.Error
	if errors.As(err, &crashed) || errors.Is(err, budget.ErrCPUBudget) {
		return fault.Failed{Reason: fmt.Sprintf(reasonProviderDown, provider)}
	}
	return err
}

func (i *served) usedRef(
	consumer extension.ID,
	iface string,
) (
	ref string,
	listed bool,
) {
	for _, candidate := range i.directory.Uses(consumer) {
		name, _, _ := strings.Cut(candidate, versionSeparator)
		if name == iface {
			return candidate, true
		}
	}
	return "", false
}

const interopSegment = "/interop-"

func serve(
	caller model.Context,
	consumer extension.ID,
	ordinal int,
	chain bound.ContextChain,
) (
	built model.Context,
	next bound.ContextChain,
	err error,
) {
	next, err = chain.Descend(consumer)
	if err != nil {
		return model.Context{}, chain, err
	}
	return model.Context{
		HostID:         caller.HostID,
		SpaceID:        caller.SpaceID,
		SpaceRoot:      caller.SpaceRoot,
		Origin:         caller.Origin,
		Caller:         consumer,
		Deadline:       caller.Deadline,
		TraceID:        caller.TraceID,
		IdempotencyKey: idempotency.Key(caller.IdempotencyKey.String() + interopSegment + strconv.Itoa(ordinal)),
	}, next, nil
}
