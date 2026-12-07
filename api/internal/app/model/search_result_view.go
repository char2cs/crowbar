package model

type SearchResultView struct {
	Results   []SearchHitView `json:"results"`
	Truncated bool            `json:"truncated"`
}
