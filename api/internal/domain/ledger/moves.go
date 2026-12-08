package ledger

type moves struct {
	pending *Move
	left    []string
	owed    *Move
	fromDir string
	here    string
}
