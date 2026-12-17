package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestReservedID(t *testing.T) {
	git := folder.ExtensionOwner("git")
	tests := []struct {
		name  string
		left  string
		right string
		same  bool
	}{
		{"the same owner, space and key", folder.ReservedID(git, "s", "k"), folder.ReservedID(git, "s", "k"), true},
		{"another key", folder.ReservedID(git, "s", "k"), folder.ReservedID(git, "s", "j"), false},
		{"another space", folder.ReservedID(git, "s", "k"), folder.ReservedID(git, "t", "k"), false},
		{"another owner", folder.ReservedID(git, "s", "k"), folder.ReservedID(folder.ExtensionOwner("flow"), "s", "k"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.same, tc.left == tc.right)
		})
	}
}
