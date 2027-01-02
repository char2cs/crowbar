package prompt

type Settled struct {
	RequestID string `json:"requestId"`
	Consumed  bool   `json:"consumed"`
	Reason    string `json:"reason"`
	TakeBack  string `json:"takeBack,omitempty"`
}
