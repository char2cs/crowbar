package domain

type TerminalScreenState struct {
	Text           string
	CursorRow      int
	CursorCol      int
	Faint          [][]bool
	BracketedPaste bool
}
