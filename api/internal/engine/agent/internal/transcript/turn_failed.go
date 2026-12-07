package transcript

type TurnFailed struct {
	Reason string `json:"reason"`
	Detail string `json:"detail,omitempty"`
	Kind   string `json:"kind,omitempty"`
}
