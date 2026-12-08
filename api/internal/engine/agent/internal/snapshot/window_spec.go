package snapshot

type WindowSpec struct {
	Rows       int64
	Bytes      int64
	Upto       int64
	PreviewCap int64
}
