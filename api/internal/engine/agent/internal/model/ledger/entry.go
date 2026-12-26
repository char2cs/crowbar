package ledger

type Entry struct {
	ThreadID  string
	RequestID string
	Text      string
	Dispatch  string
	Delivery  string
	Carrier   string
	Admit     func(State) error
}
