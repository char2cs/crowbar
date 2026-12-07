package semtok

type Delta struct {
	ResultID string `json:"resultId,omitempty"`
	Edits    []Edit `json:"edits"`
}
