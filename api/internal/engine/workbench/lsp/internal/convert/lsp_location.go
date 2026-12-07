package convert

type LSPLocation struct {
	URI   string   `json:"uri"`
	Range LSPRange `json:"range"`
}
