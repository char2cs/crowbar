package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type attachmentText struct {
	paths port.Paths
}

func (a attachmentText) Materialize(
	home string,
	threadID string,
	text string,
) string {
	return attachment.Materialize(a.paths.AttachmentsDir(home, threadID), threadID, text)
}
