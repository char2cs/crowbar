package alarm

func New(
	records Records,
) (
	writer Writer,
	reader Reader,
) {
	held := &cached{records: records}
	return held, held
}
