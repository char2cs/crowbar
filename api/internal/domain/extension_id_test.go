package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestNewExtensionID(t *testing.T) {
	for _, raw := range []string{"git", "my-ext2", "a"} {
		t.Run(raw, func(t *testing.T) {
			got, err := domain.NewExtensionID(raw)
			require.NoError(t, err)
			assert.Equal(t, raw, got.String())
		})
	}
}

func TestNewExtensionID_Invalid(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"leading digit", "2git"},
		{"leading hyphen", "-git"},
		{"uppercase", "Git"},
		{"dot", "git.x"},
		{"space", "my ext"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := domain.NewExtensionID(tc.raw)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}
