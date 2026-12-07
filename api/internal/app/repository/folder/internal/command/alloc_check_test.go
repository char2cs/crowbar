package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
)

func TestAllocated_OnlyTheExtensionThatWasGivenThePathHoldsIt(t *testing.T) {
	current := allocated(extDir + "feat-x.1")
	tests := []struct {
		name      string
		extension string
		path      string
		want      bool
	}{
		{"holder", extension, extDir + "feat-x.1", true},
		{"other extension", "flow", extDir + "feat-x.1", false},
		{"other path", extension, extDir + "feat-x.2", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, command.Allocated(current, tc.extension, tc.path))
		})
	}
}

func TestAllocated_NothingIsAllocatedInAnAggregateThatNeverExisted(t *testing.T) {
	assert.False(t, command.Allocated(nil, extension, extDir+"feat-x.1"))
}
