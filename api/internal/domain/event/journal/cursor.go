package journal

type Cursor map[string]int64

func (c Cursor) Covers(
	source string,
	seq int64,
) (
	covered bool,
) {
	return seq <= c[source]
}
