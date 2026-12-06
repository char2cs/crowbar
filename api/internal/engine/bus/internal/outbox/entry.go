package outbox

type Entry struct {
	Seq  int64
	Fact []byte
}
