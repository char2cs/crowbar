package hello

type Answer struct {
	EngineVersion     string   `json:"engine-version"`
	APIRevision       int      `json:"api-revision"`
	Features          []string `json:"features"`
	WitWorlds         []string `json:"wit-worlds"`
	MinClientRevision int      `json:"min-client-revision"`
}
