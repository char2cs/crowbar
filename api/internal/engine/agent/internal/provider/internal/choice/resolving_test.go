package choice_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type staticCatalog []agent.Provider

func (s staticCatalog) Providers(
	context.Context,
) (
	[]agent.Provider,
	error,
) {
	return s, nil
}

var errBlocked = errors.New("blocked")

type staticGate map[string]error

func (s staticGate) Blocked(
	context.Context,
) (
	map[string]error,
	error,
) {
	return s, nil
}

func (s staticGate) Require(
	_ context.Context,
	id string,
) error {
	return s[id]
}

func threeProviders() staticCatalog {
	return staticCatalog{
		{ID: "gamma", Connected: true},
		{ID: "alpha", Connected: true},
		{ID: "beta"},
	}
}

func idsOf(providers []agent.Provider) (ids []string) {
	for _, p := range providers {
		ids = append(ids, p.ID)
	}
	return ids
}

func storedIDs(
	t *testing.T,
	store *memory.Store[agent.ProviderPreference],
) (ids []string) {
	t.Helper()
	all, err := store.FindAll(t.Context())
	require.NoError(t, err)
	for _, pref := range all {
		ids = append(ids, pref.ProviderID)
	}
	slices.Sort(ids)
	return ids
}

func TestChoicesList(t *testing.T) {
	tests := []struct {
		name    string
		stored  []agent.ProviderPreference
		gate    staticGate
		wantIDs []string
	}{
		{
			name:    "unstored providers sort by id",
			wantIDs: []string{"alpha", "beta", "gamma"},
		},
		{
			name: "stored providers come first by priority",
			stored: []agent.ProviderPreference{
				{ProviderID: "gamma", Priority: 0},
				{ProviderID: "beta", Priority: 1},
			},
			wantIDs: []string{"gamma", "beta", "alpha"},
		},
		{
			name:    "blocked descriptors are left out",
			gate:    staticGate{"beta": errors.New("broken")},
			wantIDs: []string{"alpha", "gamma"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(memory.NewProviderPreferences(tt.stored...), threeProviders(), tt.gate)

			got, err := choices.List(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantIDs, idsOf(got))
		})
	}
}

func TestChoicesList_AppliesTheStoredSwitches(t *testing.T) {
	tests := []struct {
		name        string
		stored      []agent.ProviderPreference
		wantEnabled bool
		wantMCP     bool
	}{
		{name: "unset means on", wantEnabled: true, wantMCP: true},
		{name: "disabled", stored: []agent.ProviderPreference{{ProviderID: "alpha", Disabled: true}}, wantMCP: true},
		{name: "tools off", stored: []agent.ProviderPreference{{ProviderID: "alpha", MCPDisabled: true}}, wantEnabled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			catalog := staticCatalog{{ID: "alpha", Connected: true}}

			got, err := newChoices(memory.NewProviderPreferences(tt.stored...), catalog, staticGate{}).List(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantEnabled, got[0].Enabled)
			require.Equal(t, tt.wantMCP, got[0].MCPEnabled)
		})
	}
}

func TestChoicesDefault(t *testing.T) {
	off := func(ids ...string) (prefs []agent.ProviderPreference) {
		for _, id := range ids {
			prefs = append(prefs, agent.ProviderPreference{ProviderID: id, Disabled: true})
		}
		return prefs
	}
	tests := []struct {
		name      string
		stored    []agent.ProviderPreference
		preferred string
		want      string
	}{
		{name: "nothing preferred: the first that is connected", want: "alpha"},
		{name: "the preferred one, connected or not", preferred: "beta", want: "beta"},
		{name: "a preferred one that is off is passed over", stored: off("beta"), preferred: "beta", want: "alpha"},
		{name: "a preferred one nobody offers is passed over", preferred: "delta", want: "alpha"},
		{name: "a disabled one is passed over", stored: off("alpha"), want: "gamma"},
		{name: "none connected: the first enabled", stored: off("alpha", "gamma"), want: "beta"},
		{name: "none enabled", stored: off("alpha", "beta", "gamma"), preferred: "alpha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(memory.NewProviderPreferences(tt.stored...), threeProviders(), staticGate{})

			got, err := choices.Default(t.Context(), tt.preferred)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestChoicesRequireEnabled(t *testing.T) {
	tests := []struct {
		name    string
		stored  []agent.ProviderPreference
		gate    staticGate
		wantErr error
	}{
		{name: "enabled"},
		{
			name:    "disabled by the user",
			stored:  []agent.ProviderPreference{{ProviderID: "alpha", Disabled: true}},
			wantErr: choice.ErrDisabled,
		},
		{
			name:    "blocked descriptor",
			gate:    staticGate{"alpha": errBlocked},
			wantErr: errBlocked,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(memory.NewProviderPreferences(tt.stored...), staticCatalog{}, tt.gate)

			err := choices.RequireEnabled(t.Context(), "alpha")

			require.Equal(t, tt.wantErr == nil, err == nil)
			require.True(t, tt.wantErr == nil || errors.Is(err, tt.wantErr))
		})
	}
}

func TestChoicesMCPEnabled(t *testing.T) {
	tests := []struct {
		name   string
		stored []agent.ProviderPreference
		want   bool
	}{
		{name: "unset means on", want: true},
		{
			name:   "switched off",
			stored: []agent.ProviderPreference{{ProviderID: "alpha", MCPDisabled: true}},
		},
		{
			name:   "stored on",
			stored: []agent.ProviderPreference{{ProviderID: "alpha"}},
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(memory.NewProviderPreferences(tt.stored...), staticCatalog{}, staticGate{})

			got, err := choices.MCPEnabled(t.Context(), "alpha")

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestChoicesReplace(t *testing.T) {
	tests := []struct {
		name     string
		existing []agent.ProviderPreference
		submit   []agent.ProviderPreference
		want     []string
		wantCode problem.Code
	}{
		{
			name:     "replaces the stored set",
			existing: []agent.ProviderPreference{{ProviderID: "alpha"}, {ProviderID: "beta"}},
			submit:   []agent.ProviderPreference{{ProviderID: "beta", Disabled: true}, {ProviderID: "gamma"}},
			want:     []string{"beta", "gamma"},
		},
		{
			name:     "unknown provider is rejected and nothing changes",
			existing: []agent.ProviderPreference{{ProviderID: "alpha"}},
			submit:   []agent.ProviderPreference{{ProviderID: "nope"}},
			want:     []string{"alpha"},
			wantCode: problem.InvalidArgument,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs := memory.NewProviderPreferences(tt.existing...)

			err := newChoices(prefs, threeProviders(), staticGate{}).Replace(t.Context(), tt.submit)

			require.Equal(t, tt.wantCode, testutil.CodeOf(err))
			require.Equal(t, tt.want, storedIDs(t, prefs))
		})
	}
}

func TestChoicesForget_DropsOneProviderAndTheNextBecomesTheDefault(t *testing.T) {
	prefs := memory.NewProviderPreferences(
		agent.ProviderPreference{ProviderID: "gamma", Priority: 0},
		agent.ProviderPreference{ProviderID: "alpha", Priority: 1},
	)
	before, err := newChoices(prefs, threeProviders(), staticGate{}).Default(t.Context(), "")
	require.NoError(t, err)
	require.Equal(t, "gamma", before)
	left := newChoices(prefs, threeProviders()[1:], staticGate{})

	require.NoError(t, left.Forget(t.Context(), "gamma"))

	after, err := left.Default(t.Context(), "")
	require.NoError(t, err)
	require.Equal(t, "alpha", after)
	require.Equal(t, []string{"alpha"}, storedIDs(t, prefs))
	require.NoError(t, left.Forget(t.Context(), "gamma"))
	require.NoError(t, left.Replace(t.Context(), []agent.ProviderPreference{{ProviderID: "beta"}, {ProviderID: "alpha", Priority: 1}}))
}

func TestChoices_StoreFailuresAreWrapped(t *testing.T) {
	boom := errors.New("boom")
	prefs := memory.NewProviderPreferences()
	prefs.Failing = boom
	choices := newChoices(prefs, threeProviders(), staticGate{})

	_, listErr := choices.List(t.Context())
	_, defaultErr := choices.Default(t.Context(), "")
	requireErr := choices.RequireEnabled(t.Context(), "alpha")
	_, mcpErr := choices.MCPEnabled(t.Context(), "alpha")
	replaceErr := choices.Replace(t.Context(), nil)
	forgetErr := choices.Forget(t.Context(), "alpha")

	for _, err := range []error{listErr, defaultErr, requireErr, mcpErr, replaceErr, forgetErr} {
		require.ErrorIs(t, err, boom)
	}
}

func newChoices(
	prefs *memory.Store[agent.ProviderPreference],
	catalog choice.Catalog,
	gate staticGate,
) choice.Resolver {
	return choice.NewResolver(prefs, catalog, gate.Blocked, gate.Require, mcpEnabledOf(prefs))
}

func mcpEnabledOf(
	prefs *memory.Store[agent.ProviderPreference],
) func(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return func(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	) {
		pref, err := prefs.FindByKey(ctx, id)
		if err != nil {
			return false, err
		}
		return pref == nil || !pref.MCPDisabled, nil
	}
}
