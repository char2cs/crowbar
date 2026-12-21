package unviewed

type Set interface {
	Add(
		threadID string,
	)
	Remove(
		threadID string,
	)
	Has(
		threadID string,
	) bool
}
