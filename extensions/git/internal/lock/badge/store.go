package badge

type Store interface {
	Set(
		folder string,
		items []Badge,
	) error
	Clear(folder string) error
}
