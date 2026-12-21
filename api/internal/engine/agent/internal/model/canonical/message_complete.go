package canonical

type MessageComplete struct {
	TurnID    string
	MessageID string
	Text      string
	Phase     string
}
