package prompt

type UserMessage struct {
	RequestID string `json:"requestId,omitempty"`
	Text      string `json:"text"`
	Origin    string `json:"origin"`
	Delivery  string `json:"delivery,omitempty"`
	RunnerID  string `json:"runnerId,omitempty"`
	Dispatch  string `json:"dispatch,omitempty"`
	RetryOf   string `json:"retryOf,omitempty"`
	Person    bool   `json:"person,omitempty"`
}
