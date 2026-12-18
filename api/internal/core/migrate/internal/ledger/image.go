package ledger

type image struct {
	records []Record
	size    int64
	intact  int64
	absent  bool
}
