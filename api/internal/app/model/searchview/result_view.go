package searchview

type ResultView struct {
	Results   []HitView `json:"results"`
	Truncated bool      `json:"truncated"`
}
