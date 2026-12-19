package check

type StatusSink interface {
	Status(lines []StatusLine)
}
