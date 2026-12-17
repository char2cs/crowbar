package domain

type DocumentRef struct {
	Authority DocumentAuthority `json:"authority"`
	Path      string            `json:"path"`
}
