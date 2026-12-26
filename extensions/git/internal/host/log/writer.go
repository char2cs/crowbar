package log

type Writer interface {
	Debug(message string)
	Warn(message string)
}
