package contract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	reasonNotListed    = "not in manifest"
	reasonArgs         = "args are not JSON"
	reasonProviderDown = "%s crashed"
	reasonFunction     = "function %s of %s"
	grantCheckFailure  = "contract: interop %s: %w"
	useGrantPrefix     = "use:"
	versionSeparator   = "@"
)

type Interop struct {
	contract  *Contract
	directory InteropDirectory
	grants    InteropGrants
	providers InteropProviders
}

func NewInterop(
	contract *Contract,
	directory InteropDirectory,
	grants InteropGrants,
	providers InteropProviders,
) *Interop {
	return &Interop{contract: contract, directory: directory, grants: grants, providers: providers}
}

func (i *Interop) Call(
	ctx context.Context,
	caller model.Context,
	chain ContextChain,
	request InteropRequest,
) (
	result string,
	err error,
) {
	provision, err := i.admit(ctx, request)
	if err != nil {
		return "", err
	}
	if err := probeLoop(chain, request.Consumer, provision.Provider); err != nil {
		return "", err
	}
	built, _, err := i.contract.Serve(caller, request.Consumer, request.Ordinal, chain)
	if err != nil {
		return "", err
	}
	result, err = i.providers.Serve(ctx, provision.Provider, LaneOf(caller.Origin), request.Iface, request.Function, request.Args, built)
	return result, providerFailure(provision.Provider, err)
}

func (i *Interop) admit(
	ctx context.Context,
	request InteropRequest,
) (
	provision registry.Provision,
	err error,
) {
	ref, listed := i.usedRef(request.Consumer, request.Iface)
	if !listed {
		return provision, model.Denied{Denial: model.Refused{Reason: reasonNotListed}}
	}
	if err := i.grants.Check(ctx, request.Consumer, useGrant(request.Iface)); err != nil {
		return provision, wrapGrant(request.Iface, err)
	}
	provision, err = i.directory.Route(ref)
	if err != nil {
		return provision, err
	}
	if !slices.Contains(provision.Functions, request.Function) {
		return provision, model.NotFound{What: fmt.Sprintf(reasonFunction, request.Function, request.Iface)}
	}
	if !json.Valid([]byte(request.Args)) {
		return provision, model.Invalid{Reason: reasonArgs}
	}
	return provision, nil
}

func wrapGrant(
	iface string,
	err error,
) (
	wrapped error,
) {
	return fmt.Errorf(grantCheckFailure, iface, err)
}

func probeLoop(
	chain ContextChain,
	consumer domain.ExtensionID,
	provider domain.ExtensionID,
) (
	err error,
) {
	if consumer == provider {
		return model.Denied{Denial: model.Refused{Reason: loopReason}}
	}
	_, err = chain.Descend(provider)
	return err
}

func providerFailure(
	provider domain.ExtensionID,
	err error,
) (
	failure error,
) {
	var crash *runtime.CrashError
	if errors.As(err, &crash) || errors.Is(err, runtime.ErrCPUBudget) {
		return model.Failed{Reason: fmt.Sprintf(reasonProviderDown, provider)}
	}
	return err
}

func useGrant(
	iface string,
) (
	grant string,
) {
	return useGrantPrefix + iface
}

func (i *Interop) usedRef(
	consumer domain.ExtensionID,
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
