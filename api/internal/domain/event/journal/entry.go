package journal

type Entry struct {
	Seq  int64
	Fact []byte
}
