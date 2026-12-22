package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/transcript"
)

func TestBodies(t *testing.T) {
	assert.Equal(t, "a\nb\nc", transcript.NormalizeBreaks("a\r\nb\rc"))
	assert.Equal(t, "a\n  b", transcript.IndentBody("a\r\nb", "  "))
	assert.Equal(t, "ab", transcript.TruncateBody("ab", 2))
	assert.Equal(t, "ab… [shortened; 1 characters not shown]", transcript.TruncateBody("abc", 2))
}
