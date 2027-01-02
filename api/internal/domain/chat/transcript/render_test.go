package transcript_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/chat/transcript"
)

func TestRender_IndentsAndCutsEachTurn(t *testing.T) {
	got := transcript.Render([]chat.Turn{
		{Speaker: "user", Body: "one\ntwo"},
		{Speaker: "assistant", Body: strings.Repeat("x", 801)},
	})

	assert.Equal(t, "user: one\n  two\n\nassistant: "+strings.Repeat("x", 800)+"… [shortened; 1 characters not shown]\n\n", got)
}
