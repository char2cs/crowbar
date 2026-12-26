package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPermissionSettings_DefaultSeedsNewThreadsFromTheStoredLevel(t *testing.T) {
	tests := []struct {
		name   string
		stored string
	}{
		{"the widest default", "full-auto"},
		{"a stored default", "trusted"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.stored, create(t, newThreads(t, tc.stored), claude).PermissionLevel)
		})
	}
}

func TestPermissionSettings_LevelsOfAnUnknownProviderRefuseTheChange(t *testing.T) {
	threads := newThreads(t, "full-auto")
	created := create(t, threads, "no-such-provider")

	err := threads.SetPermissionLevel(t.Context(), created.ID, "trusted")

	require.Error(t, err)
}
