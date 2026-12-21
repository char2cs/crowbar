package sigil

type Marks interface {
	Guard(
		chars []string,
		escape string,
		threadID string,
		text string,
	) string
	Strip(
		chars []string,
		escape string,
		threadID string,
		text string,
	) string
}
