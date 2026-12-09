package review

type PostInput struct {
	Comment
	FilePath   string
	LineNumber int
	StartLine  int
	EndLine    int
	Side       Side
}
