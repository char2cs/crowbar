package provider_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReplaceChoicesRefusesBadPreferences(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		prefs []domain.AgentProviderPreference
	}{
		{name: "empty id", prefs: []domain.AgentProviderPreference{{ProviderID: ""}}},
		{
			name: "duplicate id",
			prefs: []domain.AgentProviderPreference{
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

	prefs := []domain.AgentProviderPreference{{ProviderID: "claude", Disabled: true}}
	engine := &fakeEngine{choices: []domain.AgentProvider{{ID: "claude"}}}
	usecase := newUsecase(engine)

	got, err := usecase.Selection.ReplaceChoices(t.Context(), prefs)

	require.NoError(t, err)
	assert.Equal(t, prefs, engine.saved)
	assert.Equal(t, engine.choices, got)
}
