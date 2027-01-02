package row

type WindowSpec struct {
	Rows    int64
	Bytes   int64
	Upto    int64
	Preview PreviewCaps
}
