package wire

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}
