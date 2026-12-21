package action

type Store interface {
	Get(folder string) []State
	Set(
		folder string,
		items []State,
	) error
}
