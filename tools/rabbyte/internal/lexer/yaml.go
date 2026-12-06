package lexer

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	yamlQuoteLeaders  = " \t\n[{,"
	yamlCommentLeader = " \t\n"
)

func YAML(src []byte) []int {
	state := &yamlState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *yamlState) token() {
	current := state.cursor.Byte()
	switch {
	case current == '#' && state.after(yamlCommentLeader):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case current == '"' && state.after(yamlQuoteLeaders):
		state.cursor.SkipString(current)
	case current == '\'' && state.after(yamlQuoteLeaders):
		state.single()
	default:
		state.cursor.Step()
	}
}

func (state *yamlState) single() {
	state.cursor.Step()
	for !state.cursor.Done() && state.cursor.Byte() != '\n' {
		if state.cursor.HasPrefix("''") {
			state.cursor.Skip(2)
			continue
		}
		closing := state.cursor.Byte() == '\''
		state.cursor.Step()
		if closing {
			return
		}
	}
}

func (state *yamlState) after(leaders string) bool {
	behind := state.cursor.Behind()
	return behind == 0 || strings.ContainsRune(leaders, rune(behind))
}
