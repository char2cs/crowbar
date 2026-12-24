package thread

const (
	PendingState = "pending"
	FailedState  = "failed"
)

func Started(
	state string,
) bool {
	return state != PendingState && state != FailedState
}
