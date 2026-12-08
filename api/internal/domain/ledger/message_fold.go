package ledger

type MessageFold struct {
	byKey   map[MessageKey]*message
	order   []*message
	ended   map[string]bool
	open    []*message
	joiners map[MessageKey][]*message
}
