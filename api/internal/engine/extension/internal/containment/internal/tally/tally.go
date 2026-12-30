package tally

type Tally interface {
	Add(
		key string,
		reason string,
	) (
		broke bool,
	)
	Forget(
		key string,
	)
	Reasons() map[string]string
}
