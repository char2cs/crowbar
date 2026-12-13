package migration

import "time"

const (
	legacyReviewOpen      = "open"
	legacyReviewSideRight = "right"
)

type legacyReviewThread struct {
	ID         string                `json:"id"`
	WsID       string                `json:"wsId"`
	FilePath   string                `json:"filePath"`
	LineNumber int                   `json:"lineNumber"`
	StartLine  int                   `json:"startLine"`
	EndLine    int                   `json:"endLine"`
	Side       string                `json:"side"`
	Status     string                `json:"status"`
	Messages   []legacyReviewMessage `json:"messages"`
	CreatedAt  time.Time             `json:"createdAt"`
}
