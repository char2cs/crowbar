package logger

type Recorder interface {
	Warn(message string)
	Messages() []string
}

type recorder struct {
	messages []string
}

func New() Recorder {
	return &recorder{}
}

func (l *recorder) Warn(message string) {
	l.messages = append(l.messages, message)
}

func (l *recorder) Messages() []string {
	return l.messages
}
