package port

type Chips interface {
	Refresh(
		space string,
		folder string,
	) error
}
