package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRename(t *testing.T) {
	tree := fixture(t)
	before, _ := tree.Folder("u-ideas")

	got, err := tree.Rename("u-ideas", " Spikes ")

	require.NoError(t, err)
	renamed, _ := got.Folder("u-ideas")
	assert.Equal(t, "Spikes", renamed.Style.Label)
	assert.Equal(t, before.Rev+1, renamed.Rev)
	assert.Equal(t, "u-ideas", before.Style.Label, "the receiver is not changed")
}

func TestRename_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		label   string
		wantErr problem.Code
	}{
		{"unknown folder", "nowhere", "x", problem.NotFound},
		{"blank name", "u-ideas", "  ", problem.InvalidArgument},
		{"an owned folder", "repo", "x", problem.Forbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).Rename(tc.id, tc.label)

			requireCode(t, tc.wantErr, err)
		})
	}
}
