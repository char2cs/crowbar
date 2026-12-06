package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

const frontmatterFence = "---"

func Astro(src []byte) []int {
	position := cursor.New(src)
	script := &scriptState{cursor: position}
	if position.HasPrefix(frontmatterFence) {
		position.Skip(len(frontmatterFence))
		script.frontmatter()
	}
	markup := &htmlState{cursor: position, expressions: true}
	for !position.Done() {
		markup.token()
	}
	return append(script.lines, markup.lines...)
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
