package model

type ContributionModal struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Entry  string   `json:"entry"`
	Size   string   `json:"size"`
	Params []string `json:"params"`
}
