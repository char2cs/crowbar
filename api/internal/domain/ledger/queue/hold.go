package queue

const (
	Held     = "held"
	Released = "released"
)

type Hold struct {
	Phase     string `json:"phase"`
	RequestID string `json:"requestId,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Detail    string `json:"detail,omitempty"`
}
