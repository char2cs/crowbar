package logring

type Snapshot struct {
	Records []Record
	Seq     uint64
	Reset   bool
}
