package searchview

type ReplaceRequestView struct {
	Query         string `json:"query"`
	Replacement   string `json:"replacement"`
	Scope         string `json:"scope"`
	CaseSensitive bool   `json:"caseSensitive"`
	WholeWord     bool   `json:"wholeWord"`
	Regex         bool   `json:"regex"`
}
