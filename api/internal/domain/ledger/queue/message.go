package queue

type Message struct {
	RequestID string  `json:"requestId"`
	Text      string  `json:"text"`
	Provider  string  `json:"provider,omitempty"`
	Choice    *Choice `json:"choice,omitempty"`
	RetryOf   string  `json:"retryOf,omitempty"`
	Person    bool    `json:"person,omitempty"`
	First     bool    `json:"first,omitempty"`
}
