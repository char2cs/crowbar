package tally

type Tally interface {
	Add(
		key string,
		reason string,
	) (
		broke bool,
	)
	Broken(
		key string,
	) bool
	Reasons() map[string]string
}
