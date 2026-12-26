package port

type Logger interface {
	Debug(message string)
	Warn(message string)
}
