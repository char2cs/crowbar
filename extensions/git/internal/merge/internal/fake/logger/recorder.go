package logger

type Recorder interface {
	Warn(message string)
	Messages() []string
}

func New() Recorder {
	return &buffer{}
}
