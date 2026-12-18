package script

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

func Expression(position *cursor.Cursor) []int {
	state := &scriptState{cursor: position, jsx: true}
	state.embedded()
	return state.lines
}

func (state *scriptState) embedded() {
	saved := state.braces
	state.braces = nil
	for !state.cursor.Done() {
		if state.cursor.Byte() == '}' && len(state.braces) == 0 {
			state.cursor.Step()
			break
		}
		state.token()
	}
	state.braces = saved
}
