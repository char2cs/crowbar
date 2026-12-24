package discussion

type Anchor struct {
	Before  []string `json:"before,omitempty"`
	Lines   []string `json:"lines"`
	Omitted int      `json:"omitted,omitempty"`
	After   []string `json:"after,omitempty"`
}
