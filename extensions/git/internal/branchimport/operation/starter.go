package operation

type Starter interface {
	Start(
		kind string,
		label string,
		folder *string,
		thread *string,
	) (
		operation Operation,
		err error,
	)
}
