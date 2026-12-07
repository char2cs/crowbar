package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHoldingFolder(t *testing.T) {
	t.Parallel()

	tests := []holdingCase{
		{name: "a running operation holds its folder", folder: "folder-a", want: runningID},
		{name: "a lapsed operation no longer holds", folder: "folder-b"},
		{name: "a finished operation no longer holds", folder: "folder-d"},
		{name: "an unknown folder is held by none", folder: "folder-x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type holdingCase struct {
	name   string
	folder string
	want   string
}

func (c holdingCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := seeded(t)

	got, err := HoldingFolder(context.Background(), ops, c.folder)

	require.NoError(t, err)
	if c.want == "" {
		assert.Nil(t, got)
		return
	}
	require.NotNil(t, got)
	assert.Equal(t, c.want, got.ID)
}
