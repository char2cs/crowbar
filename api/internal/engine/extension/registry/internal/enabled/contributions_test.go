package enabled_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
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
		want []extension.ID
	}{
		{"empty catalog", func(*testing.T) {}, nil},
		{"two enabled", func(t *testing.T) {
			t.Helper()
			require.NoError(t, catalog.Enable(contribution.Entry{ID: "alpha"}))
			require.NoError(t, catalog.Enable(contribution.Entry{ID: "beta"}))
		}, []extension.ID{"alpha", "beta"}},
		{"one disabled", func(*testing.T) { catalog.Disable("alpha") }, []extension.ID{"beta"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.step(t)

			requireSubscribing(t, held.Subscribing(), tt.want)
		})
	}
}

func requireSubscribing(
	t *testing.T,
	got []extension.ID,
	want []extension.ID,
) {
	t.Helper()
	if want == nil {
		assert.Empty(t, got)
		return
	}
	assert.Equal(t, want, got)
}
