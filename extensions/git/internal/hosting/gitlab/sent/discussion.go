package sent

type Discussion struct {
	Body     string   `json:"body"`
	Position Position `json:"position"`
}
