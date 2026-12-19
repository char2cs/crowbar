package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
)

func TestAllocated_OnlyTheExtensionThatWasGivenThePathHoldsIt(t *testing.T) {
	current := allocated(spy.ExtDir + "feat-x.1")
	tests := []struct {
		name      string
		extension string
		path      string
		want      bool
	}{
		{"holder", spy.Extension, spy.ExtDir + "feat-x.1", true},
		{"other extension", "flow", spy.ExtDir + "feat-x.1", false},
		{"other path", spy.Extension, spy.ExtDir + "feat-x.2", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, alloc.Allocated(current, tc.extension, tc.path))
		})
	}
}

func TestAllocated_NothingIsAllocatedInAnAggregateThatNeverExisted(t *testing.T) {
	assert.False(t, alloc.Allocated(nil, spy.Extension, spy.ExtDir+"feat-x.1"))
}
