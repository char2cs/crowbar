package discussion

import "time"

type Thread struct {
	ID         string    `json:"id"`
	FilePath   string    `json:"filePath"`
	LineNumber int       `json:"lineNumber"`
	StartLine  int       `json:"startLine"`
	EndLine    int       `json:"endLine"`
	Side       Side      `json:"side"`
	Status     Status    `json:"status"`
	Messages   []Message `json:"messages"`
	CreatedAt  time.Time `json:"createdAt"`
	Anchor     *Anchor   `json:"anchor,omitempty"`
}

func (t Thread) IsResolved() bool {
	return t.Status == StatusResolved
}

func (t Thread) NeedsAttention() bool {
	if t.IsResolved() || len(t.Messages) == 0 {
		return false
	}
	return !t.Messages[len(t.Messages)-1].IsAgent
}
