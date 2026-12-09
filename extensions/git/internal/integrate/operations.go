package integrate

type Operations interface {
	Start(
		kind string,
		label string,
		folder string,
	) (
		operation Operation,
		err error,
	)
}
