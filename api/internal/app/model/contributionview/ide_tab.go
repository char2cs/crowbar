package contributionview

type IDETab struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Icon  string   `json:"icon"`
	Entry string   `json:"entry"`
	When  []string `json:"when"`
}
