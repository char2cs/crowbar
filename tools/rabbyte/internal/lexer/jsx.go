package lexer

const (
	closingTag    = "</"
	lineComment   = "//"
	fragmentStart = '>'
)

func (state *scriptState) startsElement() bool {
	if !state.jsx || !state.regexAllowed() {
		return false
	}
	next := state.cursor.Ahead(1)
	return next == fragmentStart || next >= 'A' && next <= 'Z' || next >= 'a' && next <= 'z'
}

func (state *scriptState) element() {
	state.cursor.Step()
	if !state.openingTag() {
		state.children()
	}
	state.value()
}

func (state *scriptState) openingTag() (selfClosing bool) {
	for !state.cursor.Done() {
		current := state.cursor.Byte()
		switch {
		case current == '>':
			selfClosing = state.cursor.Behind() == '/'
			state.cursor.Step()
			return selfClosing
		case current == '"' || current == '\'':
			state.cursor.Step()
			state.cursor.SkipPast(string(current))
		case current == '{':
			state.cursor.Step()
			state.embedded()
		case state.cursor.HasPrefix(lineComment) || state.cursor.HasPrefix(blockOpen):
			state.token()
		default:
			state.cursor.Step()
		}
	}
	return false
}

func (state *scriptState) children() {
	for !state.cursor.Done() {
		switch {
		case state.cursor.HasPrefix(closingTag):
			state.cursor.SkipPast(">")
			return
		case state.cursor.Byte() == '<':
			state.element()
		case state.cursor.Byte() == '{':
			state.cursor.Step()
			state.embedded()
		default:
			state.cursor.Step()
		}
	}
}
