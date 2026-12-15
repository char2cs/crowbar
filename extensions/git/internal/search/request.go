package search

type request struct {
	Commit        string `json:"commit"`
	Query         string `json:"query"`
	Regex         bool   `json:"regex"`
	CaseSensitive bool   `json:"caseSensitive"`
	Limit         int    `json:"limit"`
}
