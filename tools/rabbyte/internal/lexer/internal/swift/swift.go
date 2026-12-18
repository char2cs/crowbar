package swift

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	swiftMultiline = `"""`
	toolsVersion   = "// swift-tools-version:"
	interpolation  = '('
	rawHash        = '#'
)

func Scan(src []byte) []int {
	state := &swiftState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *swiftState) token() {
	switch {
	case state.cursor.Pos() == 0 && state.cursor.HasPrefix(toolsVersion):
		state.cursor.SkipLine()
	case state.cursor.HasPrefix("//"):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case state.cursor.HasPrefix(cursor.BlockOpen):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipNested(cursor.BlockOpen, cursor.BlockClose)
	case state.cursor.Pos() == 0 && state.cursor.HasPrefix(cursor.ShebangMarker):
		state.cursor.SkipLine()
	default:
		state.stringOrStep()
	}
}

func (state *swiftState) stringOrStep() {
	hashes := 0
	for state.cursor.Ahead(hashes) == rawHash {
		hashes++
	}
	if state.cursor.Ahead(hashes) != '"' {
		state.cursor.Step()
		return
	}
	state.cursor.Skip(hashes)
	state.text(hashes)
}

func (state *swiftState) text(hashes int) {
	closer, multiline := state.opening(hashes)
	escaper := `\` + strings.Repeat("#", hashes)
	for !state.cursor.Done() {
		switch {
		case state.cursor.HasPrefix(escaper):
			state.cursor.Skip(len(escaper))
			state.escaped()
		case state.cursor.HasPrefix(closer):
			state.cursor.Skip(len(closer))
			return
		case !multiline && state.cursor.Byte() == '\n':
			return
		default:
			state.cursor.Step()
		}
	}
}

func (state *swiftState) opening(hashes int) (
	closer string,
	multiline bool,
) {
	suffix := strings.Repeat("#", hashes)
	if state.cursor.HasPrefix(swiftMultiline) {
		state.cursor.Skip(len(swiftMultiline))
		return swiftMultiline + suffix, true
	}
	state.cursor.Step()
	return `"` + suffix, false
}

func (state *swiftState) escaped() {
	if state.cursor.Byte() != interpolation {
		state.cursor.Step()
		return
	}
	state.cursor.Step()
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
