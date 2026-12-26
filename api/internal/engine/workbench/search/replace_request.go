package search

type ReplaceRequest struct {
	Query         string
	Replacement   string
	Scope         string
	CaseSensitive bool
	WholeWord     bool
	Regex         bool
}
