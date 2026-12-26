package turn

type Failed struct {
	Reason string `json:"reason"`
	Detail string `json:"detail,omitempty"`
	Kind   string `json:"kind,omitempty"`
}
