package thread

type Posting struct {
	Comment
	FilePath  string
	StartLine int
	EndLine   int
	Side      Side
}
