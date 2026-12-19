package interop_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestInteropCall(t *testing.T) {
	root := MustOrigin(t, domain.OriginKindAgent, "claude")
	tests := []struct {
		name      string
		origin    domain.Origin
		directory interopport.Directory
		grants    interopport.Grants
		providers providersFake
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
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders(`{"ok":1}`, nil),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`, Ordinal: 3},
			result:    `{"ok":1}`,
			lane:      interopport.UserLane,
			served:    1,
		},
		{
			name:      "an agent origin serves in the user lane",
			origin:    root,
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			lane:      interopport.UserLane,
			served:    1,
		},
		{
			name:      "an event origin serves in the background lane",
			origin:    MustOrigin(t, domain.OriginKindEvent, "thread.opened"),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			lane:      interopport.BackgroundLane,
			served:    1,
		},
		{
			name:      "a use without approval needs approval",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants: NewGrants(map[string]error{
				"use:" + Forge: verdict.Denied{Denial: verdict.NeedsApproval{Grant: "use:" + Forge}},
			}),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrNeedsApproval,
		},
		{
			name:      "an interface the manifest does not use is refused",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "stranger", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a provider that is off is unavailable",
			origin:    domain.UserOrigin(),
			directory: OffDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   fault.ErrUnavailable,
			wantText:  "git is off",
		},
		{
			name:      "an unknown function is not found",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "merge", Args: `{}`},
			wantErr:   fault.ErrNotFound,
		},
		{
			name:      "args that are not JSON are invalid",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{`},
			wantErr:   fault.ErrInvalid,
		},
		{
			name:      "a provider already in the chain is a loop",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			chain:     []domain.ExtensionID{"git"},
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:   "a consumer that provides the interface is a loop",
			origin: domain.UserOrigin(),
			directory: NewDirectory(
				[]registry.Provision{ForgeProvision()},
				map[domain.ExtensionID][]string{"git": {Forge + "@1.2.0"}},
			),
			grants:    Approved(),
			providers: NewProviders("", nil),
			request:   interop.Request{Consumer: "git", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a consumer already in the chain is a loop",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", nil),
			chain:     []domain.ExtensionID{"deploy"},
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			wantErr:   verdict.ErrRefused,
		},
		{
			name:      "a crashed provider fails the call",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", runtime.ErrCPUBudget),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			served:    1,
			wantErr:   fault.ErrFailed,
		},
		{
			name:      "a provider error passes through unchanged",
			origin:    domain.UserOrigin(),
			directory: ForgeDirectory(),
			grants:    Approved(),
			providers: NewProviders("", fault.Unavailable{Reason: "busy"}),
			request:   interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`},
			served:    1,
			wantErr:   fault.ErrUnavailable,
			wantText:  "busy",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewContract()
			svc := interop.New(c, tt.directory, tt.grants, tt.providers)
			caller := c.Action(SampleCall(), tt.origin)
			chain := chainOf(t, tt.chain)

			got, err := svc.Call(context.Background(), caller, chain, tt.request)

			requireOutcome(t, err, tt.wantErr, tt.wantText)
			require.Equal(t, tt.result, got)
			requireServed(t, tt.providers, tt.served, tt.lane, tt.request, tt.origin, caller)
		})
	}
}

func TestInteropCallCarriesTheDerivedKey(t *testing.T) {
	c := NewContract()
	providers := NewProviders("", nil)
	svc := interop.New(c, ForgeDirectory(), Approved(), providers)
	caller := c.Action(SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`, Ordinal: 2}

	_, err := svc.Call(context.Background(), caller, scope.Chain{}, request)

	require.NoError(t, err)
	require.Equal(t, domain.IdempotencyKey("key-1/interop-2"), providers.Served()[0].Built.IdempotencyKey)
}

func TestInteropCallStopsAtTheDepthCap(t *testing.T) {
	c := NewContract()
	providers := NewProviders("", nil)
	svc := interop.New(c, ForgeDirectory(), Approved(), providers)
	caller := c.Action(SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`}

	_, err := svc.Call(context.Background(), caller, chainOf(t, []domain.ExtensionID{"a", "b", "c", "d"}), request)

	require.ErrorIs(t, err, verdict.ErrRefused)
	require.Empty(t, providers.Served())
}

func TestInteropCallWrapsGrantStoreFailures(t *testing.T) {
	c := NewContract()
	broken := errors.New("store down")
	grants := NewGrants(map[string]error{"use:" + Forge: broken})
	svc := interop.New(c, ForgeDirectory(), grants, NewProviders("", nil))
	caller := c.Action(SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`}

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
	providers providersFake,
	served int,
	lane interopport.Lane,
	request interop.Request,
	origin domain.Origin,
	caller model.Context,
) {
	t.Helper()
	require.Len(t, providers.Served(), served)
	if served == 0 {
		return
	}
	call := providers.Served()[0]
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
	c := NewContract()
	providers := NewProviders("", nil)
	svc := interop.New(c, ForgeDirectory(), Approved(), providers)
	caller := c.Action(SampleCall(), domain.UserOrigin())
	request := interop.Request{Consumer: "deploy", Iface: Forge, Function: "pull-request-for", Args: `{}`}

	_, err := svc.Call(context.Background(), caller, chainOf(t, []domain.ExtensionID{"root"}), request)

	require.NoError(t, err)
	received := providers.Served()[0].Chain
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
		directory interopport.Directory
		consumer  domain.ExtensionID
		iface     string
		want      bool
	}{
		{name: "enabled provider", directory: ForgeDirectory(), consumer: "deploy", iface: Forge, want: true},
		{name: "provider off", directory: OffDirectory(), consumer: "deploy", iface: Forge, want: false},
		{name: "interface not in uses", directory: ForgeDirectory(), consumer: "stranger", iface: Forge, want: false},
		{name: "unknown interface", directory: ForgeDirectory(), consumer: "deploy", iface: "crowbar:other/x", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := interop.New(NewContract(), tt.directory, Approved(), NewProviders("", nil))

			require.Equal(t, tt.want, svc.Available(tt.consumer, tt.iface))
		})
	}
}

func TestInteropCatalogue(t *testing.T) {
	tests := []struct {
		name      string
		directory interopport.Directory
		available bool
	}{
		{name: "enabled provider is listed available", directory: ForgeDirectory(), available: true},
		{name: "disabled provider is listed unavailable", directory: OffDirectory()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := interop.New(NewContract(), tt.directory, Approved(), NewProviders("", nil))

			got := svc.Catalogue()

			require.Equal(t, []interop.Entry{{
				Iface:     Forge,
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
	needs := verdict.Denied{Denial: verdict.NeedsApproval{Grant: "use:" + Forge}}
	tests := []struct {
		name       string
		directory  interopport.Directory
		subscriber domain.ExtensionID
		event      string
		verdict    error
		want       bool
		wantErr    error
	}{
		{name: "holder receives the event", directory: ForgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", want: true},
		{name: "unapproved grant is acked as denied", directory: ForgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: needs},
		{name: "non-user of the interface gets nothing", directory: ForgeDirectory(), subscriber: "stranger", event: "forge.pr-changed"},
		{name: "unknown event reaches no one", directory: ForgeDirectory(), subscriber: "deploy", event: "git.other"},
		{name: "provider off delivers nothing", directory: OffDirectory(), subscriber: "deploy", event: "forge.pr-changed"},
		{name: "store failure surfaces", directory: ForgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: broken, wantErr: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants := NewGrants(map[string]error{"use:" + Forge: tt.verdict})
			svc := interop.New(NewContract(), tt.directory, grants, NewProviders("", nil))

			got, err := svc.Admits(context.Background(), tt.subscriber, tt.event)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}
