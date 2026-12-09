package lifecycle

type SpawnSigilGuard interface {
	Guard(
		chars []string,
		escape string,
		threadID string,
		text string,
	) string
}
