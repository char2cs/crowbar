package slot

type Revisions interface {
	Advance(
		space string,
	) uint64
}
