package prompt

type TurnOrder interface {
	InTurnOrder(
		threadID string,
		run func(),
	)
}
