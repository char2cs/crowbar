package hunk

type Patch struct {
	Text      string `json:"text"`
	Lines     int    `json:"lines"`
	Truncated bool   `json:"truncated"`
	Whole     bool   `json:"whole"`
	Next      int    `json:"next"`
}
