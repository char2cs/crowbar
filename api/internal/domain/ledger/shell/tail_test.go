package shell_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
)

func TestTail_KeepsTheEndOfTheOutputWithinItsBoundAtALineStart(t *testing.T) {
	assert.Equal(t, "a\nb", shell.Tail("a\nb\n\n"))
	assert.Empty(t, shell.Tail(""))

	long := strings.Repeat("0123456789\n", 400) + "last"
	tail := shell.Tail(long)
	assert.LessOrEqual(t, len(tail), shell.TailBytes)
	assert.True(t, strings.HasSuffix(tail, "\nlast"))
	assert.True(t, strings.HasPrefix(tail, "0123456789"), "cut at a line start")
}

func TestStatusEnds(t *testing.T) {
	for _, status := range []string{shell.Finished, shell.Failed, shell.Stopped} {
		assert.True(t, shell.StatusEnds(status), status)
	}
	for _, status := range []string{"", "running", "exploded"} {
		assert.False(t, shell.StatusEnds(status), status)
	}
}
