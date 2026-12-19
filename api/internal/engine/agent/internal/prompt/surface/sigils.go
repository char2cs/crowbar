package surface

type Sigils interface {
	Guard(
		chars []string,
		escape string,
		threadID string,
		text string,
	) string
}
