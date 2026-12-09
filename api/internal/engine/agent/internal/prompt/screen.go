package prompt

type Screen struct {
	Text           string
	CursorRow      int
	CursorCol      int
	Faint          [][]bool
	BracketedPaste bool
}
