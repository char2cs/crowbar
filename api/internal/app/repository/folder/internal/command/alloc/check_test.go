package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
)

func TestAllocated_OnlyTheExtensionThatWasGivenThePathHoldsIt(t *testing.T) {
	current := allocated(ExtDir + "feat-x.1")
	tests := []struct {
		name      string
		extension string
		path      string
		want      bool
	}{
		{"holder", Extension, ExtDir + "feat-x.1", true},
		{"other extension", "flow", ExtDir + "feat-x.1", false},
		{"other path", Extension, ExtDir + "feat-x.2", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, alloc.Held(current, tc.extension, tc.path))
		})
	}
}

func TestAllocated_NothingIsAllocatedInAnAggregateThatNeverExisted(t *testing.T) {
	assert.False(t, alloc.Held(nil, Extension, ExtDir+"feat-x.1"))
}
