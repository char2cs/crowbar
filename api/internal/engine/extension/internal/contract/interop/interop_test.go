package interop_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

const forge = "crowbar:forge/hosting"

type fakeDirectory struct {
	provisions []registry.Provision
	uses       map[extension.ID][]string
}

func (d fakeDirectory) Route(
	requested string,
) (
	registry.Provision,
	error,
) {
	for _, provision := range d.provisions {
		if provision.Interface+"@"+provision.Version != requested {
			continue
		}
		if !provision.Available {
			return registry.Provision{}, fault.Unavailable{Reason: string(provision.Provider) + " is off"}
		}
		return provision, nil
	}
	return registry.Provision{}, fault.NotFound{What: requested}
}

func (d fakeDirectory) Uses(
	id extension.ID,
) []string {
	return d.uses[id]
}

func (d fakeDirectory) Catalogue() registry.Catalogue {
	return registry.Catalogue{Interfaces: d.provisions}
}

type fakeGrants struct {
	verdicts map[string]error
}

func (g fakeGrants) Check(
	_ context.Context,
	_ extension.ID,
	capability registry.Capability,
) error {
	return g.verdicts[string(capability)]
}

type servedCall struct {
	provider extension.ID
	lane     interopport.InteropLane
	iface    string
	function string
	args     string
	built    model.Context
	chain    bound.ContextChain
}

type fakeProviders struct {
	result string
	err    error
	served []servedCall
}

func (p *fakeProviders) Serve(
	_ context.Context,
	provider extension.ID,
	lane interopport.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain bound.ContextChain,
) (
	result string,
	err error,
) {
	p.served = append(p.served, servedCall{provider, lane, iface, function, args, built, chain})
	return p.result, p.err
}

func forgeProvision() registry.Provision {
	return registry.Provision{
		Interface: forge,
		Version:   "1.2.0",
		Provider:  "git",
		Available: true,
		Functions: []registry.Function{{Name: "pull-request-for"}},
		Events:    []registry.Event{{Name: "forge.pr-changed"}},
	}
}

func forgeDirectory() fakeDirectory {
	return fakeDirectory{
		provisions: []registry.Provision{forgeProvision()},
		uses:       map[extension.ID][]string{"deploy": {forge + "@1.2.0"}},
	}
}

func offDirectory() fakeDirectory {
	off := forgeDirectory()
	off.provisions[0].Available = false
	return off
}

func approved() fakeGrants {
	return fakeGrants{verdicts: map[string]error{}}
}

func TestInteropCall(t *testing.T) {
	root := mustOrigin(t, origin.KindAgent, "claude")
	tests := []struct {
		name      string
		origin    origin.Origin
		directory fakeDirectory
		grants    fakeGrants
		providers *fakeProviders
		chain     []extension.ID
		request   interopport.InteropRequest
		result    string
		lane      interopport.InteropLane
		served    int
		wantErr   error
		wantText  string
	}{
		{
			name:      "routes to the enabled provider in the user lane",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{result: `{"ok":1}`},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`, Ordinal: 3},
			result:    `{"ok":1}`,
			lane:      interopport.InteropUserLane,
			served:    1,
		},
		{
			name:      "an agent origin serves in the user lane",
			origin:    root,
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			lane:      interopport.InteropUserLane,
			served:    1,
		},
		{
			name:      "an event origin serves in the background lane",
			origin:    mustOrigin(t, origin.KindEvent, "thread.opened"),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			lane:      interopport.InteropBackgroundLane,
			served:    1,
		},
		{
			name:      "a use without approval needs approval",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants: fakeGrants{verdicts: map[string]error{
				"use:" + forge: verdict.Denied{Denial: verdict.NeedsApproval{Grant: "use:" + forge}},
			}},
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrNeedsApproval,
		},
		{
			name:      "an interface the manifest does not use is refused",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "stranger", Iface: forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a provider that is off is unavailable",
			origin:    origin.User(),
			directory: offDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   fault.ErrUnavailable,
			wantText:  "git is off",
		},
		{
			name:      "an unknown function is not found",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "merge", Args: `{}`},
			wantErr:   fault.ErrNotFound,
		},
		{
			name:      "args that are not JSON are invalid",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{`},
			wantErr:   fault.ErrInvalid,
		},
		{
			name:      "a provider already in the chain is a loop",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			chain:     []extension.ID{"git"},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:   "a consumer that provides the interface is a loop",
			origin: origin.User(),
			directory: fakeDirectory{
				provisions: []registry.Provision{forgeProvision()},
				uses:       map[extension.ID][]string{"git": {forge + "@1.2.0"}},
			},
			grants:    approved(),
			providers: &fakeProviders{},
			request:   interopport.InteropRequest{Consumer: "git", Iface: forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a consumer already in the chain is a loop",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{},
			chain:     []extension.ID{"deploy"},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a crashed provider fails the call",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{err: budget.ErrCPUBudget},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			served:    1,
			wantErr:   fault.ErrFailed,
		},
		{
			name:      "a provider error passes through unchanged",
			origin:    origin.User(),
			directory: forgeDirectory(),
			grants:    approved(),
			providers: &fakeProviders{err: fault.Unavailable{Reason: "busy"}},
			request:   interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`},
			served:    1,
			wantErr:   fault.ErrUnavailable,
			wantText:  "busy",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newContract()
			interop := interop.NewInterop(c, tt.directory, tt.grants, tt.providers)
			caller := c.Action(sampleCall(), tt.origin)
			chain := chainOf(t, tt.chain)

			got, err := interop.Call(context.Background(), caller, chain, tt.request)

			requireOutcome(t, err, tt.wantErr, tt.wantText)
			require.Equal(t, tt.result, got)
			requireServed(t, tt.providers, tt.served, tt.lane, tt.request, tt.origin, caller)
		})
	}
}

func TestInteropCallCarriesTheDerivedKey(t *testing.T) {
	c := newContract()
	providers := &fakeProviders{}
	interop := interop.NewInterop(c, forgeDirectory(), approved(), providers)
	caller := c.Action(sampleCall(), origin.User())
	request := interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`, Ordinal: 2}

	_, err := interop.Call(context.Background(), caller, bound.ContextChain{}, request)

	require.NoError(t, err)
	require.Equal(t, idempotency.Key("key-1/interop-2"), providers.served[0].built.IdempotencyKey)
}

func TestInteropCallStopsAtTheDepthCap(t *testing.T) {
	c := newContract()
	providers := &fakeProviders{}
	interop := interop.NewInterop(c, forgeDirectory(), approved(), providers)
	caller := c.Action(sampleCall(), origin.User())
	request := interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`}

	_, err := interop.Call(context.Background(), caller, chainOf(t, []extension.ID{"a", "b", "c", "d"}), request)

	require.ErrorIs(t, err, verdict.ErrRefused)
	require.Empty(t, providers.served)
}

func TestInteropCallWrapsGrantStoreFailures(t *testing.T) {
	c := newContract()
	broken := errors.New("store down")
	grants := fakeGrants{verdicts: map[string]error{"use:" + forge: broken}}
	interop := interop.NewInterop(c, forgeDirectory(), grants, &fakeProviders{})
	caller := c.Action(sampleCall(), origin.User())
	request := interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`}

	_, err := interop.Call(context.Background(), caller, bound.ContextChain{}, request)

	require.ErrorIs(t, err, broken)
}

func chainOf(
	t *testing.T,
	members []extension.ID,
) (
	chain bound.ContextChain,
) {
	t.Helper()
	for _, member := range members {
		next, err := chain.Descend(member)
		require.NoError(t, err)
		chain = next
	}
	return chain
}

func requireOutcome(
	t *testing.T,
	err error,
	wantErr error,
	wantText string,
) {
	t.Helper()
	require.ErrorIs(t, err, wantErr)
	if wantText != "" {
		require.ErrorContains(t, err, wantText)
	}
}

func requireServed(
	t *testing.T,
	providers *fakeProviders,
	served int,
	lane interopport.InteropLane,
	request interopport.InteropRequest,
	origin origin.Origin,
	caller model.Context,
) {
	t.Helper()
	require.Len(t, providers.served, served)
	if served == 0 {
		return
	}
	call := providers.served[0]
	require.Equal(t, extension.ID("git"), call.provider)
	require.Equal(t, lane, call.lane)
	require.Equal(t, request.Function, call.function)
	require.Equal(t, request.Iface, call.iface)
	require.Equal(t, request.Consumer, call.built.Caller)
	require.Equal(t, origin, call.built.Origin)
	require.Equal(t, caller.Deadline, call.built.Deadline)
	require.Empty(t, call.built.Params)
}

func TestInteropCallHandsTheProviderTheDescendedChain(t *testing.T) {
	c := newContract()
	providers := &fakeProviders{}
	interop := interop.NewInterop(c, forgeDirectory(), approved(), providers)
	caller := c.Action(sampleCall(), origin.User())
	request := interopport.InteropRequest{Consumer: "deploy", Iface: forge, Function: "pull-request-for", Args: `{}`}

	_, err := interop.Call(context.Background(), caller, chainOf(t, []extension.ID{"root"}), request)

	require.NoError(t, err)
	received := providers.served[0].chain
	require.Equal(t, 3, received.Depth())
	_, err = received.Descend("git")
	require.ErrorIs(t, err, verdict.ErrRefused)
	_, err = received.Descend("deploy")
	require.ErrorIs(t, err, verdict.ErrRefused)
	_, err = received.Descend("other")
	require.NoError(t, err)
}
