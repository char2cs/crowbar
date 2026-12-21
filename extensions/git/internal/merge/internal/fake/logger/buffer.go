package logger

type buffer struct {
	messages []string
}

func (l *buffer) Warn(message string) {
	l.messages = append(l.messages, message)
}

func (l *buffer) Messages() []string {
	return l.messages
}

func New() Recorder {
	return &buffer{}
}
