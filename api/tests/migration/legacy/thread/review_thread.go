package thread

import "time"

const (
	ReviewOpen      = "open"
	ReviewSideRight = "right"
)

type ReviewThread struct {
	ID         string          `json:"id"`
	WsID       string          `json:"wsId"`
	FilePath   string          `json:"filePath"`
	LineNumber int             `json:"lineNumber"`
	StartLine  int             `json:"startLine"`
	EndLine    int             `json:"endLine"`
	Side       string          `json:"side"`
	Status     string          `json:"status"`
	Messages   []ReviewMessage `json:"messages"`
	CreatedAt  time.Time       `json:"createdAt"`
}
