package message

const IndexComplete = -1

type AssistantText struct {
	MessageID string `json:"messageId"`
	Index     int    `json:"index"`
	Final     bool   `json:"final,omitempty"`
	Text      string `json:"text"`
	Phase     string `json:"phase,omitempty"`
	Reply     string `json:"reply,omitempty"`
}
