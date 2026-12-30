package family_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const startsASessionOfItsOwn = `setsid bash -c 'echo $$ > "$2"; read line < "$1"' bash "$1" "$2" & wait`

func TestTable_AChildInASessionOfItsOwnIsFoundThroughItsParent(t *testing.T) {
	grown := planted(t, startsASessionOfItsOwn)

	assert.Contains(t, members(t, grown.leader), grown.child)
}
