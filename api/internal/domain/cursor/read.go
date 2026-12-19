package cursor

type Read map[string]int64

func (c Read) Covers(
	source string,
	seq int64,
) (
	covered bool,
) {
	return seq <= c[source]
}
