package sent

type Draft struct {
	Note     string    `json:"note"`
	Position *Position `json:"position,omitempty"`
}
