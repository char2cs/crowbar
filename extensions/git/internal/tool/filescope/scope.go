package filescope

type Scope struct {
	Base    string        `json:"base"`
	Files   []ScopeFile   `json:"files"`
	Outline []FileOutline `json:"outline"`
	Total   int           `json:"total"`
}
