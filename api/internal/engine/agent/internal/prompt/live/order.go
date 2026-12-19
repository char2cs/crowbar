package live

type Order interface {
	InTurnOrder(
		threadID string,
		run func(),
	)
}
