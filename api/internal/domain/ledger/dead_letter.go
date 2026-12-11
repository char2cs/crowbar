package ledger

type DeadLetter struct {
	ChatID   string
	RunnerID string
	Provider string
	Event    string
	Reason   string
	Payload  []byte
}
