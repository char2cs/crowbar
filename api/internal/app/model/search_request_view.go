package model

type SearchRequestView struct {
	Query         string   `json:"query"`
	CaseSensitive bool     `json:"caseSensitive"`
	WholeWord     bool     `json:"wholeWord"`
	Regex         bool     `json:"regex"`
	Include       []string `json:"include"`
	Exclude       []string `json:"exclude"`
}
