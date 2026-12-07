package ledger

type PromptSettled struct {
	RequestID string `json:"requestId"`
	Consumed  bool   `json:"consumed"`
	Reason    string `json:"reason"`
}
