package search

type SearchRequest struct {
	Query         string
	CaseSensitive bool
	WholeWord     bool
	Regex         bool
	Include       []string
	Exclude       []string
}
