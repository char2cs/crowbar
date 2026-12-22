package interop_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	witinterop "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/interop"
)

func newInteropImport(
	providers *fakeProviders,
	directory fakeDirectory,
) witinterop.Host {
	return interop.New("deploy", directory, approved(), providers, callstate.NewCallStates(), func(extension.ID) {})
}

func BoundCall(
	t *testing.T,
) context.Context {
	t.Helper()
	return bound.Bind(context.Background(), contextFor(event.UserOrigin()))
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
		{name: "a bound call is served", ctx: BoundCall, function: "pull-request-for", wantServed: 1, wantOk: `{"ok":1}`},
		{name: "an unlisted function fails the call", ctx: BoundCall, function: "nope", wantFailed: true},
		{name: "an unbound call fails", ctx: func(*testing.T) context.Context { return context.Background() }, function: "pull-request-for", wantFailed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			providers := &fakeProviders{result: `{"ok":1}`}
			imported := newInteropImport(providers, forgeDirectory())

			got, err := imported.Call(tt.ctx(t), forge, tt.function, `{}`)

			require.NoError(t, err)
			require.Equal(t, tt.wantFailed, got.Failed)
			require.Len(t, providers.served, tt.wantServed)
			require.Equal(t, tt.wantOk, got.Ok)
		})
	}
}

func TestInteropImportNumbersItsCallsWithinOneCall(t *testing.T) {
	providers := &fakeProviders{result: `{}`}
	imported := newInteropImport(providers, forgeDirectory())
	var keys []idempotency.Key
	ctx := callstate.WithState(BoundCall(t), callstate.New(nil, nil, ""))
	for range 2 {
		_, err := imported.Call(ctx, forge, "pull-request-for", `{}`)
		require.NoError(t, err)
	}
	for _, served := range providers.served {
		keys = append(keys, served.built.IdempotencyKey)
	}
	require.Equal(t, []idempotency.Key{"key-1/interop-0", "key-1/interop-1"}, keys)
}

func TestInteropImportCarriesTheBoundChain(t *testing.T) {
	providers := &fakeProviders{result: `{}`}
	imported := newInteropImport(providers, forgeDirectory())
	chain, err := descend([]extension.ID{"outer"})
	require.NoError(t, err)

	_, err = imported.Call(bound.BindChain(BoundCall(t), chain), forge, "pull-request-for", `{}`)

	require.NoError(t, err)
	require.Equal(t, 3, providers.served[0].chain.Depth())
}

func TestInteropImportAvailable(t *testing.T) {
	tests := []struct {
		name      string
		directory fakeDirectory
		iface     string
		want      bool
	}{
		{name: "a used, enabled interface", directory: forgeDirectory(), iface: forge, want: true},
		{name: "a provider that is off", directory: offDirectory(), iface: forge, want: false},
		{name: "an interface the manifest does not use", directory: forgeDirectory(), iface: "crowbar:other/x", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			imported := newInteropImport(&fakeProviders{}, tt.directory)

			got, err := imported.Available(context.Background(), tt.iface)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestInteropImportCatalogue(t *testing.T) {
	imported := newInteropImport(&fakeProviders{}, forgeDirectory())

	got, err := imported.Catalogue(context.Background())

	require.NoError(t, err)
	require.Equal(t, []witinterop.Entry{{
		Iface:     forge,
		Functions: []string{"pull-request-for"},
		Events:    []string{"forge.pr-changed"},
		Provider:  "git",
		Available: true,
	}}, got)
}

func descend(
	path []extension.ID,
) (
	chain bound.ContextChain,
	err error,
) {
	for _, owner := range path {
		chain, err = chain.Descend(owner)
		if err != nil {
			return chain, err
		}
	}
	return chain, nil
}

type refusedCallCase struct {
	name  string
	iface string
	want  []extension.ID
}

func TestInteropImportCountsARefusedCall(t *testing.T) {
	tests := []refusedCallCase{
		{name: "an interface it does not use", iface: "nobody:offers/this", want: []extension.ID{"deploy"}},
		{name: "a function that does not exist is no denial", iface: forge},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type countedIDs struct {
	ids []extension.ID
}

func (c *countedIDs) add(
	id extension.ID,
) {
	c.ids = append(c.ids, id)
}

func (tt refusedCallCase) check(t *testing.T) {
	counted := &countedIDs{}
	host := interop.New("deploy", forgeDirectory(), approved(), &fakeProviders{}, callstate.NewCallStates(), counted.add)

	result, err := host.Call(BoundCall(t), tt.iface, "nope", "{}")

	require.NoError(t, err)
	require.True(t, result.Failed)
	require.Equal(t, tt.want, counted.ids)
}
