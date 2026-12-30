package seal

type Book interface {
	Seal(
		threadID string,
	)
	Unseal(
		threadID string,
	)
	Sealed(
		threadID string,
	) bool
}
