package message

type SendRequest struct {
	Thread    string
	Text      string
	RequestID string
	RetryOf   string
	Provider  string
	Selection *SendSelection
}
