package toolcheck

type StatusSink interface {
	Status(lines []StatusLine)
}
