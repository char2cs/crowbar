package placement

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/port"
)

type placer func(
	files port.Files,
	threads []discussion.Thread,
) []discussion.Thread
