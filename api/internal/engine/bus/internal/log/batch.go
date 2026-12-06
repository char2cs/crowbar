package log

type Batch struct {
	Facts  []Fact
	Resync []Marker
	Next   int64
}
