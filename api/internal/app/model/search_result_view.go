package model

type SearchResultView struct {
	FilePath   string `json:"filePath"`
	LineNumber int    `json:"lineNumber"`
	LineText   string `json:"lineText"`
	MatchStart int    `json:"matchStart"`
	MatchEnd   int    `json:"matchEnd"`
}
