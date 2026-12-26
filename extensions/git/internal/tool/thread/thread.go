package thread

type Thread struct {
	ID         string
	FilePath   string
	StartLine  int
	EndLine    int
	Side       Side
	IsResolved bool
	Messages   []Message
}

func (t Thread) NeedsAttention() bool {
	if t.IsResolved || len(t.Messages) == 0 {
		return false
	}
	return !t.Messages[len(t.Messages)-1].IsAgent
}
