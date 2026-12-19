package action

type Actions interface {
	Get(folder string) []State
	Set(
		folder string,
		items []State,
	) error
}
