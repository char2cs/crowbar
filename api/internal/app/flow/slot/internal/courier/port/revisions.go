package port

type Revisions interface {
	Advance(
		space string,
	) uint64
}
