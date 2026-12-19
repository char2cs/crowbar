package owned_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

func TestReservedID(t *testing.T) {
	git := folder.ExtensionOwner("git")
	tests := []struct {
		name  string
		left  string
		right string
		same  bool
	}{
		{"the same owner, space and key", owned.ReservedID(git, "s", "k"), owned.ReservedID(git, "s", "k"), true},
		{"another key", owned.ReservedID(git, "s", "k"), owned.ReservedID(git, "s", "j"), false},
		{"another space", owned.ReservedID(git, "s", "k"), owned.ReservedID(git, "t", "k"), false},
		{"another owner", owned.ReservedID(git, "s", "k"), owned.ReservedID(folder.ExtensionOwner("flow"), "s", "k"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.same, tc.left == tc.right)
		})
	}
}
