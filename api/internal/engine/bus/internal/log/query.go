package log

type Query struct {
	Source string
	After  int64
	Limit  int
	Filter func(Fact) bool
}
