package selection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/selection"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCheckPreferencesRefusesBadPreferences(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		prefs []domainagent.ProviderPreference
	}{
		{name: "empty id", prefs: []domainagent.ProviderPreference{{ProviderID: ""}}},
		{
			name: "duplicate id",
			prefs: []domainagent.ProviderPreference{
				{ProviderID: "claude"},
				{ProviderID: "claude", Priority: 1},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			engine := &fakeEngine{}

			_, err := selection.New(engine, engine).ReplaceChoices(t.Context(), tc.prefs)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Nil(t, engine.saved)
		})
	}
}
