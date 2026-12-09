package forge

type StatusSink interface {
	Status(lines []StatusLine)
}
