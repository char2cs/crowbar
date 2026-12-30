package family_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTable_FindsAProgramAndItsChild(t *testing.T) {
	grown := planted(t, waitsForItsChild)

	assert.Subset(t, members(t, grown.leader), []int{grown.leader.Group, grown.child})
}
