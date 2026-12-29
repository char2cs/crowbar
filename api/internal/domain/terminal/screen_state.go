package terminal

type ScreenState struct {
	Text           string
	CursorRow      int
	CursorCol      int
	Faint          [][]bool
	BracketedPaste bool
	Unfinished     bool
}
