package registry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name    string
		ids     []string
		wantErr error
	}{
		{name: "every live id has a scenario", ids: []string{"UF-THR-03", "UF-GIT-05"}},
		{name: "id has no scenario", ids: []string{"UF-THR-03"}, wantErr: registry.ErrMissingScenario},
		{name: "scenario names an unknown id", ids: []string{"UF-THR-03", "UF-GIT-05", "UF-THR-99"}, wantErr: registry.ErrUnknownScenario},
		{name: "retired id still has a scenario", ids: []string{"UF-THR-03", "UF-GIT-05", "UF-THR-24"}, wantErr: registry.ErrRetiredScenario},
	}
	flows := loadRegistry(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			found, err := registry.LoadScenarios(scenarioFS(tc.ids...))
			require.NoError(t, err)
			require.ErrorIs(t, flows.Check(found), tc.wantErr)
		})
	}
}

func TestCheckReportsEveryFailure(t *testing.T) {
	flows := loadRegistry(t)
	found, err := registry.LoadScenarios(scenarioFS("UF-THR-99"))
	require.NoError(t, err)
	failure := flows.Check(found)
	require.ErrorIs(t, failure, registry.ErrMissingScenario)
	require.ErrorIs(t, failure, registry.ErrUnknownScenario)
}

func TestCheckPresentToleratesMissingScenarios(t *testing.T) {
	tests := []struct {
		name    string
		ids     []string
		wantErr error
	}{
		{name: "a missing scenario is not a failure", ids: []string{"UF-THR-03"}},
		{name: "an unknown id still fails", ids: []string{"UF-THR-03", "UF-THR-99"}, wantErr: registry.ErrUnknownScenario},
		{name: "a retired id with a scenario still fails", ids: []string{"UF-THR-03", "UF-THR-24"}, wantErr: registry.ErrRetiredScenario},
	}
	flows := loadRegistry(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			found, err := registry.LoadScenarios(scenarioFS(tc.ids...))
			require.NoError(t, err)
			requireCheck(t, flows.CheckPresent(found), tc.wantErr)
		})
	}
}

func requireCheck(
	t *testing.T,
	err error,
	want error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, want)
}
