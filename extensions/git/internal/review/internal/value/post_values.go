package value

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
)

type PostValues struct {
	Target
	FilePath   string          `json:"filePath"`
	LineNumber int             `json:"lineNumber"`
	StartLine  int             `json:"startLine"`
	EndLine    int             `json:"endLine"`
	Side       discussion.Side `json:"side"`
	Author     string          `json:"author"`
	IsAgent    bool            `json:"isAgent"`
	Body       string          `json:"body"`
}
