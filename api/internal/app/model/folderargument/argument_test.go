package folderargument_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
)

func TestCleanLabel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		label string
		want  string
		err   error
	}{
		{"trimmed", "  repo ", "repo", nil},
		{"blank", "   ", "", folderargument.ErrLabelRequired},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := folderargument.CleanLabel(tc.label)

			require.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRequireSpaceAndID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		space string
		id    string
		err   error
	}{
		{"missing space", "", "f1", folderargument.ErrSpaceRequired},
		{"missing id", "s1", "", folderargument.ErrIDRequired},
		{"both", "s1", "f1", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.ErrorIs(t, folderargument.RequireSpaceAndID(tc.space, tc.id), tc.err)
		})
	}
}

func TestRequireSpaceAndIndex(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		space string
		index int
		err   error
	}{
		{"missing space", "", 0, folderargument.ErrSpaceRequired},
		{"negative index", "s1", -1, folderargument.ErrIndexInvalid},
		{"first index", "s1", 0, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.ErrorIs(t, folderargument.RequireSpaceAndIndex(tc.space, tc.index), tc.err)
		})
	}
}
