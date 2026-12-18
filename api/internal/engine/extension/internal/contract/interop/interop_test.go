package interop_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interoptest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestInteropCall(t *testing.T) {
	root := scopetest.MustOrigin(t, domain.OriginKindAgent, "claude")
	tests := []struct {
		name      string
		origin    domain.Origin
		directory interoptest.FakeDirectory
		grants    interoptest.FakeGrants
		providers *interoptest.FakeProviders
		chain     []domain.ExtensionID
		request   interop.Request
		result    string
		lane      interopport.Lane
		served    int
		wantErr   error
		wantText  string
	}{
		{
			name:      "routes to the enabled provider in the user lane",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{Result: `{"ok":1}`},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`, Ordinal: 3},
			result:    `{"ok":1}`,
			lane:      interopport.UserLane,
			served:    1,
		},
		{
			name:      "an agent origin serves in the user lane",
			origin:    root,
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			lane:      interopport.UserLane,
			served:    1,
		},
		{
			name:      "an event origin serves in the background lane",
			origin:    scopetest.MustOrigin(t, domain.OriginKindEvent, "thread.opened"),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			lane:      interopport.BackgroundLane,
			served:    1,
		},
		{
			name:      "a use without approval needs approval",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants: interoptest.FakeGrants{Verdicts: map[string]error{
				"use:" + interoptest.Forge: verdict.Denied{Denial: verdict.NeedsApproval{Grant: "use:" + interoptest.Forge}},
			}},
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrNeedsApproval,
		},
		{
			name:      "an interface the manifest does not use is refused",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "stranger", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a provider that is off is unavailable",
			origin:    domain.UserOrigin(),
			directory: interoptest.OffDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   fault.ErrUnavailable,
			wantText:  "git is off",
		},
		{
			name:      "an unknown function is not found",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "merge", Args: `{}`},
			wantErr:   fault.ErrNotFound,
		},
		{
			name:      "args that are not JSON are invalid",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{`},
			wantErr:   fault.ErrInvalid,
		},
		{
			name:      "a provider already in the chain is a loop",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			chain:     []domain.ExtensionID{"git"},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:   "a consumer that provides the interface is a loop",
			origin: domain.UserOrigin(),
			directory: interoptest.FakeDirectory{
				Provisions: []registry.Provision{interoptest.ForgeProvision()},
				Listed:     map[domain.ExtensionID][]string{"git": {interoptest.Forge + "@1.2.0"}},
			},
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			request:   interop.Request{Consumer: "git", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a consumer already in the chain is a loop",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{},
			chain:     []domain.ExtensionID{"deploy"},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a crashed provider fails the call",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{Err: runtime.ErrCPUBudget},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			served:    1,
			wantErr:   fault.ErrFailed,
		},
		{
			name:      "a provider error passes through unchanged",
			origin:    domain.UserOrigin(),
			directory: interoptest.ForgeDirectory(),
			grants:    interoptest.Approved(),
			providers: &interoptest.FakeProviders{Err: fault.Unavailable{Reason: "busy"}},
			request:   interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`},
			served:    1,
			wantErr:   fault.ErrUnavailable,
			wantText:  "busy",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := scopetest.NewContract()
			svc := interop.New(c, tt.directory, tt.grants, tt.providers)
			caller := c.Action(scopetest.SampleCall(), tt.origin)
			chain := chainOf(t, tt.chain)

			got, err := svc.Call(context.Background(), caller, chain, tt.request)

			requireOutcome(t, err, tt.wantErr, tt.wantText)
			require.Equal(t, tt.result, got)
			requireServed(t, tt.providers, tt.served, tt.lane, tt.request, tt.origin, caller)
		})
	}
}

func TestInteropCallCarriesTheDerivedKey(t *testing.T) {
	c := scopetest.NewContract()
	providers := &interoptest.FakeProviders{}
	svc := interop.New(c, interoptest.ForgeDirectory(), interoptest.Approved(), providers)
	caller := c.Action(scopetest.SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`, Ordinal: 2}

	_, err := svc.Call(context.Background(), caller, scope.Chain{}, request)

	require.NoError(t, err)
	require.Equal(t, domain.IdempotencyKey("key-1/interop-2"), providers.Served[0].Built.IdempotencyKey)
}

func TestInteropCallStopsAtTheDepthCap(t *testing.T) {
	c := scopetest.NewContract()
	providers := &interoptest.FakeProviders{}
	svc := interop.New(c, interoptest.ForgeDirectory(), interoptest.Approved(), providers)
	caller := c.Action(scopetest.SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`}

	_, err := svc.Call(context.Background(), caller, chainOf(t, []domain.ExtensionID{"a", "b", "c", "d"}), request)

	require.ErrorIs(t, err, verdict.ErrRefused)
	require.Empty(t, providers.Served)
}

func TestInteropCallWrapsGrantStoreFailures(t *testing.T) {
	c := scopetest.NewContract()
	broken := errors.New("store down")
	grants := interoptest.FakeGrants{Verdicts: map[string]error{"use:" + interoptest.Forge: broken}}
	svc := interop.New(c, interoptest.ForgeDirectory(), grants, &interoptest.FakeProviders{})
	caller := c.Action(scopetest.SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`}

	_, err := svc.Call(context.Background(), caller, scope.Chain{}, request)

	require.ErrorIs(t, err, broken)
}

func chainOf(
	t *testing.T,
	members []domain.ExtensionID,
) (
	chain scope.Chain,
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
	providers *interoptest.FakeProviders,
	served int,
	lane interopport.Lane,
	request interop.Request,
	origin domain.Origin,
	caller model.Context,
) {
	t.Helper()
	require.Len(t, providers.Served, served)
	if served == 0 {
		return
	}
	call := providers.Served[0]
	require.Equal(t, domain.ExtensionID("git"), call.Provider)
	require.Equal(t, lane, call.Lane)
	require.Equal(t, request.Function, call.Function)
	require.Equal(t, request.Iface, call.Iface)
	require.Equal(t, request.Consumer, call.Built.Caller)
	require.Equal(t, origin, call.Built.Origin)
	require.Equal(t, caller.Deadline, call.Built.Deadline)
	require.Empty(t, call.Built.Params)
}

func TestInteropCallHandsTheProviderTheDescendedChain(t *testing.T) {
	c := scopetest.NewContract()
	providers := &interoptest.FakeProviders{}
	svc := interop.New(c, interoptest.ForgeDirectory(), interoptest.Approved(), providers)
	caller := c.Action(scopetest.SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: `{}`}

	_, err := svc.Call(context.Background(), caller, chainOf(t, []domain.ExtensionID{"root"}), request)

	require.NoError(t, err)
	received := providers.Served[0].Chain
	require.Equal(t, 3, received.Depth())
	_, err = received.Descend("git")
	require.ErrorIs(t, err, verdict.ErrRefused)
	_, err = received.Descend("deploy")
	require.ErrorIs(t, err, verdict.ErrRefused)
	_, err = received.Descend("other")
	require.NoError(t, err)
}

func TestInteropAvailable(t *testing.T) {
	tests := []struct {
		name      string
		directory interoptest.FakeDirectory
		consumer  domain.ExtensionID
		iface     string
		want      bool
	}{
		{name: "enabled provider", directory: interoptest.ForgeDirectory(), consumer: "deploy", iface: interoptest.Forge, want: true},
		{name: "provider off", directory: interoptest.OffDirectory(), consumer: "deploy", iface: interoptest.Forge, want: false},
		{name: "interface not in uses", directory: interoptest.ForgeDirectory(), consumer: "stranger", iface: interoptest.Forge, want: false},
		{name: "unknown interface", directory: interoptest.ForgeDirectory(), consumer: "deploy", iface: "crowbar:other/x", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := interop.New(scopetest.NewContract(), tt.directory, interoptest.Approved(), &interoptest.FakeProviders{})

			require.Equal(t, tt.want, svc.Available(tt.consumer, tt.iface))
		})
	}
}

func TestInteropCatalogue(t *testing.T) {
	tests := []struct {
		name      string
		directory interoptest.FakeDirectory
		available bool
	}{
		{name: "enabled provider is listed available", directory: interoptest.ForgeDirectory(), available: true},
		{name: "disabled provider is listed unavailable", directory: interoptest.OffDirectory()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := interop.New(scopetest.NewContract(), tt.directory, interoptest.Approved(), &interoptest.FakeProviders{})

			got := svc.Catalogue()

			require.Equal(t, []interop.Entry{{
				Iface:     interoptest.Forge,
				Functions: []string{"pull-request-for"},
				Events:    []string{"forge.pr-changed"},
				Provider:  "git",
				Available: tt.available,
			}}, got)
		})
	}
}

func TestInteropAdmits(t *testing.T) {
	broken := errors.New("store down")
	needs := verdict.Denied{Denial: verdict.NeedsApproval{Grant: "use:" + interoptest.Forge}}
	tests := []struct {
		name       string
		directory  interoptest.FakeDirectory
		subscriber domain.ExtensionID
		event      string
		verdict    error
		want       bool
		wantErr    error
	}{
		{name: "holder receives the event", directory: interoptest.ForgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", want: true},
		{name: "unapproved grant is acked as denied", directory: interoptest.ForgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: needs},
		{name: "non-user of the interface gets nothing", directory: interoptest.ForgeDirectory(), subscriber: "stranger", event: "forge.pr-changed"},
		{name: "unknown event reaches no one", directory: interoptest.ForgeDirectory(), subscriber: "deploy", event: "git.other"},
		{name: "provider off delivers nothing", directory: interoptest.OffDirectory(), subscriber: "deploy", event: "forge.pr-changed"},
		{name: "store failure surfaces", directory: interoptest.ForgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: broken, wantErr: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants := interoptest.FakeGrants{Verdicts: map[string]error{"use:" + interoptest.Forge: tt.verdict}}
			svc := interop.New(scopetest.NewContract(), tt.directory, grants, &interoptest.FakeProviders{})

			got, err := svc.Admits(context.Background(), tt.subscriber, tt.event)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}
