package consumerhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/consumerhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func newInteropImport(
	providers providersFake,
	directory interopport.Directory,
) consumerhost.Consumer {
	interop := interop.New(NewContract(), directory, Approved(), providers)
	return consumerhost.New("deploy", interop, callstate.NewStates())
}

func boundCall(
	t *testing.T,
) context.Context {
	t.Helper()
	return bound.Bind(context.Background(), UserContext(t))
}

func TestInteropImportCall(t *testing.T) {
	tests := []struct {
		name       string
		ctx        func(t *testing.T) context.Context
		function   string
		wantFailed bool
		wantOk     string
		wantServed int
	}{
		{name: "a bound call is served", ctx: boundCall, function: "pull-request-for", wantServed: 1, wantOk: `{"ok":1}`},
		{name: "an unlisted function fails the call", ctx: boundCall, function: "nope", wantFailed: true},
		{name: "an unbound call fails", ctx: func(*testing.T) context.Context { return context.Background() }, function: "pull-request-for", wantFailed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			providers := NewProviders(`{"ok":1}`, nil)
			imported := newInteropImport(providers, ForgeDirectory())

			got, err := imported.Call(tt.ctx(t), Forge, tt.function, `{}`)

			require.NoError(t, err)
			require.Equal(t, tt.wantFailed, got.Failed)
			require.Len(t, providers.Served(), tt.wantServed)
			require.Equal(t, tt.wantOk, got.Ok)
		})
	}
}

func TestInteropImportNumbersItsCallsWithinOneCall(t *testing.T) {
	providers := NewProviders(`{}`, nil)
	imported := newInteropImport(providers, ForgeDirectory())
	var keys []domain.IdempotencyKey
	instance := &fakeInstance{Results: []any{runtime.Result[runtime.ActionResult, runtime.Error]{}}}
	instance.Inspect = func(ctx context.Context) {
		for range 2 {
			_, err := imported.Call(ctx, Forge, "pull-request-for", `{}`)
			require.NoError(t, err)
		}
	}

	_, err := NewExports(instance).Action(context.Background(), "a", UserContext(t), "{}")

	require.NoError(t, err)
	for _, served := range providers.Served() {
		keys = append(keys, served.Built.IdempotencyKey)
	}
	require.Equal(t, []domain.IdempotencyKey{"key-1/interop-0", "key-1/interop-1"}, keys)
}

func TestInteropImportCarriesTheBoundChain(t *testing.T) {
	providers := NewProviders(`{}`, nil)
	imported := newInteropImport(providers, ForgeDirectory())
	chain, err := Descend([]domain.ExtensionID{"outer"})
	require.NoError(t, err)

	_, err = imported.Call(bound.BindChain(boundCall(t), chain), Forge, "pull-request-for", `{}`)

	require.NoError(t, err)
	require.Equal(t, 3, providers.Served()[0].Chain.Depth())
}

func TestInteropImportAvailable(t *testing.T) {
	tests := []struct {
		name      string
		directory interopport.Directory
		iface     string
		want      bool
	}{
		{name: "a used, enabled interface", directory: ForgeDirectory(), iface: Forge, want: true},
		{name: "a provider that is off", directory: OffDirectory(), iface: Forge, want: false},
		{name: "an interface the manifest does not use", directory: ForgeDirectory(), iface: "crowbar:other/x", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			imported := newInteropImport(NewProviders("", nil), tt.directory)

			got, err := imported.Available(context.Background(), tt.iface)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestInteropImportCatalogue(t *testing.T) {
	imported := newInteropImport(NewProviders("", nil), ForgeDirectory())

	got, err := imported.Catalogue(context.Background())

	require.NoError(t, err)
	require.Equal(t, []runtime.InteropEntry{{
		Iface:     Forge,
		Functions: []string{"pull-request-for"},
		Events:    []string{"forge.pr-changed"},
		Provider:  "git",
		Available: true,
	}}, got)
}
