package rowaction

type Store interface {
	Set(
		folder string,
		items []State,
	) error
}
