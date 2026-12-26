package unviewed

type ViewedState interface {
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
