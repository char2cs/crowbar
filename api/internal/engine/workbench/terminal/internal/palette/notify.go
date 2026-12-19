package palette

const (
	notifyDark  = "\x1b[?997;1n"
	notifyLight = "\x1b[?997;2n"
)

func NotifySequence(
	mode Mode,
) []byte {
	if mode == Dark {
		return []byte(notifyDark)
	}
	return []byte(notifyLight)
}
