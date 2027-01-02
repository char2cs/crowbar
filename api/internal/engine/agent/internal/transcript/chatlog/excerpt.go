package chatlog

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/chat/transcript"
)

const excerptHead = "The last %d of %d turns of another thread in Crowbar, oldest first.\n\n"

func Excerpt(
	turns []Turn,
) string {
	window := transcript.Recent(len(turns), 0, 0)
	recent := turns[window.Start:window.End]
	return fmt.Sprintf(excerptHead, len(recent), len(turns)) + transcript.Render(recent)
}
