package logger

type Recorder interface {
	Warn(message string)
	Messages() []string
}
