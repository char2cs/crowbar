package enabled_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/enabled"
)

func enabling(
	t *testing.T,
	entries ...contribution.Entry,
) *enabled.Contributions {
	t.Helper()
	catalog := contribution.NewCatalog()
	for _, entry := range entries {
		require.NoError(t, catalog.Enable(entry))
	}
	return enabled.New(catalog)
}

func TestContributionsSubscribing(t *testing.T) {
	catalog := contribution.NewCatalog()
	held := enabled.New(catalog)
	tests := []struct {
		name string
		step func(t *testing.T)
		want []domain.ExtensionID
	}{
		{"empty catalog", func(*testing.T) {}, nil},
		{"two enabled", func(t *testing.T) {
			require.NoError(t, catalog.Enable(contribution.Entry{ID: "alpha"}))
			require.NoError(t, catalog.Enable(contribution.Entry{ID: "beta"}))
		}, []domain.ExtensionID{"alpha", "beta"}},
		{"one disabled", func(*testing.T) { catalog.Disable("alpha") }, []domain.ExtensionID{"beta"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.step(t)

			if tt.want == nil {
				assert.Empty(t, held.Subscribing())
				return
			}
			assert.Equal(t, tt.want, held.Subscribing())
		})
	}
}
