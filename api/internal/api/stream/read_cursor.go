package stream

type ReadCursor map[string]int64

func (c ReadCursor) Covers(
	source string,
	seq int64,
) (
	covered bool,
) {
	return seq <= c[source]
}
