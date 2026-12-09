package lock

type Actions interface {
	Get(folder string) []ActionState
	Set(
		folder string,
		items []ActionState,
	) error
}
