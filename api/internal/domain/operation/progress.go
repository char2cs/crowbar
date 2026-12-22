package operation

type Progress struct {
	Percent *uint8 `json:"percent,omitempty"`
	Text    string `json:"text,omitempty"`
}
