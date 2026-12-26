package spaceargument_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
)

func TestRequireID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		err  error
	}{
		{"empty", "", spaceargument.ErrIDEmpty},
		{"blank", "  ", spaceargument.ErrIDEmpty},
		{"filled", "s1", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.ErrorIs(t, spaceargument.RequireID(tc.id), tc.err)
		})
	}
}

func TestRequireName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
		err   error
	}{
		{"trimmed", " Work ", "Work", nil},
		{"blank", "  ", "", spaceargument.ErrNameEmpty},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := spaceargument.RequireName(tc.input)

			require.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.want, got)
		})
	}
}
