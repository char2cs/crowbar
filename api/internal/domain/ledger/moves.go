package ledger

type moves struct {
	pending *Move
	failed  *Move
	left    []string
	owed    *Move
	fromDir string
	here    string
}
