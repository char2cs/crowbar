package branchimport

type choice struct {
	Value   string  `json:"value"`
	Label   string  `json:"label"`
	Icon    *string `json:"icon"`
	Enabled bool    `json:"enabled"`
}
