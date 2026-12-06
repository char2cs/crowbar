package event

const (
	OpSub   = "sub"
	OpUnsub = "unsub"
)

type Request struct {
	Op    string `json:"op"`
	Scope string `json:"scope"`
	Since int64  `json:"since,omitempty"`
	Bytes int64  `json:"bytes,omitempty"`
}
