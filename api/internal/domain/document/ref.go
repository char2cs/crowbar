package document

type Ref struct {
	Authority Authority `json:"authority"`
	Path      string    `json:"path"`
}
