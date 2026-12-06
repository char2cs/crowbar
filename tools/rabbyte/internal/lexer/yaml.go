package lexer

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	yamlScalarLeaders = ":-?[{,"
	yamlCommentLeader = " \t\n"
	yamlBlanks        = " \t"
	yamlSingleEscape  = "''"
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
	case current == '"' && state.startsScalar():
		state.cursor.SkipLiteral(current)
	case current == '\'' && state.startsScalar():
		state.single()
	default:
		state.cursor.Step()
	}
}

func (state *yamlState) single() {
	state.cursor.Step()
	for !state.cursor.Done() {
		if state.cursor.HasPrefix(yamlSingleEscape) {
			state.cursor.Skip(len(yamlSingleEscape))
			continue
		}
		closing := state.cursor.Byte() == '\''
		state.cursor.Step()
		if closing {
			return
		}
	}
}

func (state *yamlState) startsScalar() bool {
	for offset := -1; ; offset-- {
		behind := state.cursor.Ahead(offset)
		if behind == 0 || behind == '\n' {
			return true
		}
		if !strings.ContainsRune(yamlBlanks, rune(behind)) {
			return strings.ContainsRune(yamlScalarLeaders, rune(behind))
		}
	}
}

func (state *yamlState) after(leaders string) bool {
	behind := state.cursor.Behind()
	return behind == 0 || strings.ContainsRune(leaders, rune(behind))
}
