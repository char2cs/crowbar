package env

type BinPath interface {
	Resolve(
		name string,
	) string
}
