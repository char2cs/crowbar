package callstate

type Holder interface {
	Hold(
		id string,
	) (
		release func(),
	)
}
