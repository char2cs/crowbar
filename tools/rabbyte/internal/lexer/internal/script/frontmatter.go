package script

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

const frontmatterFence = "---"

func Frontmatter(position *cursor.Cursor) []int {
	state := &scriptState{cursor: position}
	if !position.HasPrefix(frontmatterFence) {
		return nil
	}
	position.Skip(len(frontmatterFence))
	state.frontmatter()
	return state.lines
}

func (state *scriptState) frontmatter() {
	for !state.cursor.Done() {
		if state.cursor.Behind() == '\n' && state.cursor.HasPrefix(frontmatterFence) {
			state.cursor.Skip(len(frontmatterFence))
			return
		}
		state.token()
	}
}
