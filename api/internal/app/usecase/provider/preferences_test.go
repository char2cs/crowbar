package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReplaceChoicesRefusesBadPreferences(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		prefs []agent.ProviderPreference
	}{
		{name: "empty id", prefs: []agent.ProviderPreference{{ProviderID: ""}}},
		{
			name: "duplicate id",
			prefs: []agent.ProviderPreference{
				{ProviderID: "claude"},
				{ProviderID: "claude", Priority: 1},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			engine := &fakeEngine{}
			usecase := newUsecase(engine)

			_, err := usecase.Selection.ReplaceChoices(t.Context(), tc.prefs)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Nil(t, engine.saved)
		})
	}
}

func TestReplaceChoicesReturnsTheResolvedChoices(t *testing.T) {
	t.Parallel()

	prefs := []agent.ProviderPreference{{ProviderID: "claude", Disabled: true}}
	engine := &fakeEngine{choices: []agent.Provider{{ID: "claude"}}}
	usecase := newUsecase(engine)

	got, err := usecase.Selection.ReplaceChoices(t.Context(), prefs)

	require.NoError(t, err)
	assert.Equal(t, prefs, engine.saved)
	assert.Equal(t, engine.choices, got)
}
