package interop

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	reasonNotListed    = "not in manifest"
	reasonArgs         = "args are not JSON"
	reasonProviderDown = "%s crashed"
	reasonFunction     = "function %s of %s"
	grantCheckFailure  = "contract: interop %s: %w"
	versionSeparator   = "@"
)

type Interop interface {
	Call(
		ctx context.Context,
		caller model.Context,
		chain scope.Chain,
		request Request,
	) (
		result string,
		err error,
	)
	Available(
		consumer domain.ExtensionID,
		iface string,
	) (
		available bool,
	)
	Catalogue() (
		entries []Entry,
	)
	Admits(
		ctx context.Context,
		subscriber domain.ExtensionID,
		event string,
	) (
		admitted bool,
		err error,
	)
}
type interop struct {
	server    Server
	directory interopport.Directory
	grants    interopport.Grants
	providers interopport.Providers
}

func New(
	server Server,
	directory interopport.Directory,
	grants interopport.Grants,
	providers interopport.Providers,
) Interop {
	return &interop{server: server, directory: directory, grants: grants, providers: providers}
}

func (i *interop) Call(
	ctx context.Context,
	caller model.Context,
	chain scope.Chain,
	request Request,
) (
	result string,
	err error,
) {
	provision, err := i.admit(ctx, request)
	if err != nil {
		return "", err
	}
	built, consumed, err := i.server.Serve(caller, request.Consumer, request.Ordinal, chain)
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

func (i *interop) admit(
	ctx context.Context,
	request Request,
) (
	provision registry.Provision,
	err error,
) {
	ref, listed := i.usedRef(request.Consumer, request.Iface)
	if !listed {
		return provision, verdict.Denied{Denial: verdict.Refused{Reason: reasonNotListed}}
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
	provider domain.ExtensionID,
	err error,
) (
	failure error,
) {
	var crash *runtime.CrashError
	if errors.As(err, &crash) || errors.Is(err, runtime.ErrCPUBudget) {
		return fault.Failed{Reason: fmt.Sprintf(reasonProviderDown, provider)}
	}
	return err
}

func (i *interop) usedRef(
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

func (i *interop) Available(
	consumer domain.ExtensionID,
	iface string,
) (
	available bool,
) {
	ref, listed := i.usedRef(consumer, iface)
	if !listed {
		return false
	}
	_, err := i.directory.Route(ref)
	return err == nil
}

func (i *interop) Catalogue() (
	entries []Entry,
) {
	for _, provision := range i.directory.Catalogue().Interfaces {
		entries = append(entries, entryOf(provision))
	}
	return entries
}

func entryOf(
	provision registry.Provision,
) (
	entry Entry,
) {
	functions := make([]string, 0, len(provision.Functions))
	for _, function := range provision.Functions {
		functions = append(functions, function.Name)
	}
	events := make([]string, 0, len(provision.Events))
	for _, event := range provision.Events {
		events = append(events, event.Name)
	}
	return Entry{
		Iface:     provision.Interface,
		Functions: functions,
		Events:    events,
		Provider:  provision.Provider,
		Available: provision.Available,
	}
}

func (i *interop) Admits(
	ctx context.Context,
	subscriber domain.ExtensionID,
	event string,
) (
	admitted bool,
	err error,
) {
	provision, provided := i.providing(event)
	if !provided {
		return false, nil
	}
	if _, listed := i.usedRef(subscriber, provision.Interface); !listed {
		return false, nil
	}
	err = i.grants.Check(ctx, subscriber, registry.UseCapability(provision.Interface))
	var denied verdict.Denied
	if errors.As(err, &denied) {
		return false, nil
	}
	if err != nil {
		return false, wrapGrant(provision.Interface, err)
	}
	return true, nil
}

func (i *interop) providing(
	event string,
) (
	provision registry.Provision,
	found bool,
) {
	for _, candidate := range i.directory.Catalogue().Interfaces {
		if candidate.Available && declares(candidate, event) {
			return candidate, true
		}
	}
	return provision, false
}

func declares(
	provision registry.Provision,
	event string,
) (
	declared bool,
) {
	for _, held := range provision.Events {
		if held.Name == event {
			return true
		}
	}
	return false
}
