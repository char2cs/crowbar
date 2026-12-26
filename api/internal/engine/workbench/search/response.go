package search

type Response struct {
	Results   []Result `json:"results"`
	Truncated bool     `json:"truncated"`
}
