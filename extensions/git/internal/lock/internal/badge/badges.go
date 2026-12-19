package badge

type Badges interface {
	Set(
		folder string,
		items []Badge,
	) error
	Clear(folder string) error
}
