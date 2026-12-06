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
	yamlBlockHeads    = "|>"
	yamlBlockLeaders  = ":-"
	yamlBlockOptions  = "+-0123456789"
	yamlItemMarker    = "- "
	yamlItemLeader    = "-"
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
	case strings.ContainsRune(yamlBlockHeads, rune(current)) && state.startsBlock():
		state.block()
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

func (state *yamlState) startsBlock() bool {
	if !state.followsLeader(yamlBlockLeaders) {
		return false
	}
	offset := state.runEnd(1, yamlBlockOptions)
	blanksEnd := state.runEnd(offset, yamlBlanks)
	ending := state.cursor.Ahead(blanksEnd)
	return ending == 0 || ending == '\n' || ending == '#' && blanksEnd > offset
}

func (state *yamlState) runEnd(
	offset int,
	set string,
) int {
	for strings.ContainsRune(set, rune(state.cursor.Ahead(offset))) {
		offset++
	}
	return offset
}

func (state *yamlState) followsLeader(leaders string) bool {
	for offset := -1; ; offset-- {
		behind := state.cursor.Ahead(offset)
		if !strings.ContainsRune(yamlBlanks, rune(behind)) {
			return strings.ContainsRune(leaders, rune(behind))
		}
	}
}

func (state *yamlState) block() {
	parent := state.headIndent()
	if state.followsLeader(yamlItemLeader) {
		parent -= len(yamlItemMarker)
	}
	state.cursor.Skip(state.runEnd(1, yamlBlockOptions))
	state.cursor.Skip(state.runEnd(0, yamlBlanks))
	if state.cursor.Byte() == '#' {
		state.lines = append(state.lines, state.cursor.Line())
	}
	state.cursor.SkipLine()
	state.cursor.Step()
	for !state.cursor.Done() && state.blockLine(parent) {
		state.cursor.SkipLine()
		state.cursor.Step()
	}
}

func (state *yamlState) blockLine(parent int) bool {
	indent := state.runEnd(0, yamlBlanks)
	first := state.cursor.Ahead(indent)
	if first == '\n' || first == 0 {
		return true
	}
	if indent <= parent {
		return false
	}
	isShebang := first == '#' && state.cursor.Ahead(indent+1) == '!'
	if first == '#' && !isShebang {
		state.lines = append(state.lines, state.cursor.Line())
	}
	return true
}

func (state *yamlState) headIndent() int {
	start := 0
	for state.cursor.Ahead(start-1) != 0 && state.cursor.Ahead(start-1) != '\n' {
		start--
	}
	indent := 0
	for offset := start; ; {
		switch {
		case strings.ContainsRune(yamlBlanks, rune(state.cursor.Ahead(offset))):
			indent++
			offset++
		case state.cursor.Ahead(offset) == '-' && state.cursor.Ahead(offset+1) == ' ':
			indent += len(yamlItemMarker)
			offset += len(yamlItemMarker)
		default:
			return indent
		}
	}
}
