package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

const (
	basicBlock   = `"""`
	literalBlock = `'''`
)

func TOML(src []byte) []int {
	state := &tomlState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *tomlState) token() {
	current := state.cursor.Byte()
	switch {
	case current == '#':
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case state.cursor.HasPrefix(basicBlock):
		state.cursor.Skip(len(basicBlock))
		state.cursor.SkipPast(basicBlock)
	case state.cursor.HasPrefix(literalBlock):
		state.cursor.Skip(len(literalBlock))
		state.cursor.SkipPast(literalBlock)
	case current == '"' || current == '\'':
		state.cursor.SkipString(current)
	default:
		state.cursor.Step()
	}
}
