package search

const (
	SideOld = "old"
	SideNew = "new"
)

type Hit struct {
	Path       string `json:"path"`
	Side       string `json:"side"`
	LineNumber int    `json:"lineNumber"`
	Preview    string `json:"preview"`
}
