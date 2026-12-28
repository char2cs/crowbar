package toolcheck

type FactSink interface {
	Facts(title string, facts []Fact)
}
