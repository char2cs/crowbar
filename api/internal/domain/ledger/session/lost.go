package session

const ReasonMovedAway = "resumed in another chat"

type Lost struct {
	Provider  string `json:"provider"`
	SessionID string `json:"sessionId"`
	Reason    string `json:"reason"`
	MovedTo   string `json:"movedTo,omitempty"`
}
