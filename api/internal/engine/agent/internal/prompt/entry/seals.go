package entry

type Seals interface {
	Sealed(
		threadID string,
	) bool
}
