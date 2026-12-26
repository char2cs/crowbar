package operation

type Port interface {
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
