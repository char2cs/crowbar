package review

type postValues struct {
	target
	FilePath   string `json:"filePath"`
	LineNumber int    `json:"lineNumber"`
	StartLine  int    `json:"startLine"`
	EndLine    int    `json:"endLine"`
	Side       Side   `json:"side"`
	Author     string `json:"author"`
	IsAgent    bool   `json:"isAgent"`
	Body       string `json:"body"`
}
