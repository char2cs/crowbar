package schedule

type Chips interface {
	Set(
		space string,
		folder string,
		threads []string,
	) error
	Pull(
		space string,
		folder string,
		pull Pull,
	) error
	Release(thread string) error
}
