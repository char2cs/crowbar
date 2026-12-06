package ledger

type record struct {
	ChatID string
	Seq    int64
	Kind   string
	TurnID string
	Scope  string
	At     int64
	Body   []byte
}
