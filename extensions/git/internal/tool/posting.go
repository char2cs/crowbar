package tool

type Posting struct {
	Comment
	FilePath  string
	StartLine int
	EndLine   int
	Side      Side
}
