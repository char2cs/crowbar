package port

type BinPath interface {
	Resolve(
		name string,
	) string
}
