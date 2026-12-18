package consumerhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export/exporttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/consumerhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interoptest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func newInteropImport(
	providers interoptest.Providers,
	directory interopport.Directory,
) consumerhost.Consumer {
	interop := interop.New(scopetest.NewContract(), directory, interoptest.Approved(), providers)
	return consumerhost.New("deploy", interop, callstate.NewStates())
}

func boundCall(
	t *testing.T,
) context.Context {
	t.Helper()
	return bound.Bind(context.Background(), exporttest.UserContext(t))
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
			providers := interoptest.NewProviders(`{"ok":1}`, nil)
			imported := newInteropImport(providers, interoptest.ForgeDirectory())

			got, err := imported.Call(tt.ctx(t), interoptest.Forge, tt.function, `{}`)

			require.NoError(t, err)
			require.Equal(t, tt.wantFailed, got.Failed)
			require.Len(t, providers.Served(), tt.wantServed)
			require.Equal(t, tt.wantOk, got.Ok)
		})
	}
}

func TestInteropImportNumbersItsCallsWithinOneCall(t *testing.T) {
	providers := interoptest.NewProviders(`{}`, nil)
	imported := newInteropImport(providers, interoptest.ForgeDirectory())
	var keys []domain.IdempotencyKey
	instance := &exporttest.FakeInstance{Results: []any{runtime.Result[runtime.ActionResult, runtime.Error]{}}}
	instance.Inspect = func(ctx context.Context) {
		for range 2 {
			_, err := imported.Call(ctx, interoptest.Forge, "pull-request-for", `{}`)
			require.NoError(t, err)
		}
	}

	_, err := exporttest.NewExports(instance).Action(context.Background(), "a", exporttest.UserContext(t), "{}")

	require.NoError(t, err)
	for _, served := range providers.Served() {
		keys = append(keys, served.Built.IdempotencyKey)
	}
	require.Equal(t, []domain.IdempotencyKey{"key-1/interop-0", "key-1/interop-1"}, keys)
}

func TestInteropImportCarriesTheBoundChain(t *testing.T) {
	providers := interoptest.NewProviders(`{}`, nil)
	imported := newInteropImport(providers, interoptest.ForgeDirectory())
	chain, err := scopetest.Descend([]domain.ExtensionID{"outer"})
	require.NoError(t, err)

	_, err = imported.Call(bound.BindChain(boundCall(t), chain), interoptest.Forge, "pull-request-for", `{}`)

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
		{name: "a used, enabled interface", directory: interoptest.ForgeDirectory(), iface: interoptest.Forge, want: true},
		{name: "a provider that is off", directory: interoptest.OffDirectory(), iface: interoptest.Forge, want: false},
		{name: "an interface the manifest does not use", directory: interoptest.ForgeDirectory(), iface: "crowbar:other/x", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			imported := newInteropImport(interoptest.NewProviders("", nil), tt.directory)

			got, err := imported.Available(context.Background(), tt.iface)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestInteropImportCatalogue(t *testing.T) {
	imported := newInteropImport(interoptest.NewProviders("", nil), interoptest.ForgeDirectory())

	got, err := imported.Catalogue(context.Background())

	require.NoError(t, err)
	require.Equal(t, []runtime.InteropEntry{{
		Iface:     interoptest.Forge,
		Functions: []string{"pull-request-for"},
		Events:    []string{"forge.pr-changed"},
		Provider:  "git",
		Available: true,
	}}, got)
}
