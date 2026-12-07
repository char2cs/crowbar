package session

type ScreenState struct {
	Text           string
	CursorRow      int
	CursorCol      int
	Faint          [][]bool
	BracketedPaste bool
}
