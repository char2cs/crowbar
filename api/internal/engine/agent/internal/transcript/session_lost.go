package transcript

type SessionLost struct {
	Provider  string `json:"provider"`
	SessionID string `json:"sessionId"`
	Reason    string `json:"reason"`
	MovedTo   string `json:"movedTo,omitempty"`
}
