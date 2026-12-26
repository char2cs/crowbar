package typed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"

	"github.com/stretchr/testify/assert"
)

func TestNewMarks_EscapesAnOwnAttachmentSentFirstAndStripsTheEscape(t *testing.T) {
	marks := typed.NewMarks()
	image := "![a](chats/" + threadID + "/attachments/a.png)"

	guarded := marks.Guard([]string{"!"}, " ", threadID, image)

	assert.Equal(t, " "+image, guarded)
	assert.Equal(t, image, marks.Strip([]string{"!"}, " ", threadID, guarded))
}
