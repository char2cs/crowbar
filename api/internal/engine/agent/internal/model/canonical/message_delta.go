package canonical

type MessageDelta struct {
	TurnID    string
	MessageID string

	Index     int
	Sequenced bool

	Final bool

	Text string
}
