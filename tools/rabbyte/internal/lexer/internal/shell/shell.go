package shell

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	wordBoundaries = " \t\n;&|("
	substitution   = "$("
	herestring     = "<<<"
	heredoc        = "<<"
)

func Scan(src []byte) []int {
	state := &shellState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *shellState) token() {
	switch state.cursor.Byte() {
	case cursor.Escape:
		state.cursor.Skip(cursor.EscapeWidth)
	case '\'':
		state.cursor.SkipLiteral('\'')
	case '"':
		state.quoted()
	case '<':
		state.redirect()
	case '#':
		state.hash()
	case '\n':
		state.cursor.Step()
		state.heredocBody()
	default:
		state.cursor.Step()
	}
}

func (state *shellState) quoted() {
	state.cursor.Step()
	for !state.cursor.Done() {
		switch {
		case state.cursor.Byte() == cursor.Escape:
			state.cursor.Skip(cursor.EscapeWidth)
		case state.cursor.Byte() == '"':
			state.cursor.Step()
			return
		case state.cursor.HasPrefix(substitution):
			state.cursor.Skip(len(substitution))
			state.command()
		default:
			state.cursor.Step()
		}
	}
}

func (state *shellState) command() {
	depth := 1
	for !state.cursor.Done() && depth > 0 {
		switch state.cursor.Byte() {
		case '(':
			depth++
			state.cursor.Step()
		case ')':
			depth--
			state.cursor.Step()
		default:
			state.token()
		}
	}
}

func (state *shellState) hash() {
	if state.cursor.Pos() == 0 && state.cursor.HasPrefix(cursor.ShebangMarker) {
		state.cursor.SkipLine()
		return
	}
	behind := state.cursor.Behind()
	if behind != 0 && !strings.ContainsRune(wordBoundaries, rune(behind)) {
		state.cursor.Step()
		return
	}
	state.lines = append(state.lines, state.cursor.Line())
	state.cursor.SkipLine()
}

func (state *shellState) redirect() {
	if state.cursor.HasPrefix(herestring) {
		state.cursor.Skip(len(herestring))
		return
	}
	if !state.cursor.HasPrefix(heredoc) {
		state.cursor.Step()
		return
	}
	state.cursor.Skip(len(heredoc))
	state.tabbed = state.cursor.Byte() == '-'
	if state.tabbed {
		state.cursor.Step()
	}
	state.skipBlanks()
	state.delimiter = state.readDelimiter()
}

func (state *shellState) skipBlanks() {
	for state.cursor.Byte() == ' ' || state.cursor.Byte() == '\t' {
		state.cursor.Step()
	}
}

func (state *shellState) readDelimiter() string {
	quote := state.cursor.Byte()
	if quote == '\'' || quote == '"' {
		state.cursor.Step()
	}
	start := state.cursor.Pos()
	state.cursor.SkipIdent()
	delimiter := state.cursor.Slice(start)
	if state.cursor.Byte() == quote {
		state.cursor.Step()
	}
	return delimiter
}

func (state *shellState) heredocBody() {
	if state.delimiter == "" {
		return
	}
	for !state.cursor.Done() {
		start := state.cursor.Pos()
		state.cursor.SkipLine()
		text := state.cursor.Slice(start)
		state.cursor.Step()
		if state.tabbed {
			text = strings.TrimLeft(text, "\t")
		}
		if text == state.delimiter {
			break
		}
	}
	state.delimiter = ""
}
