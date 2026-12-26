package mergescript

type Recorder interface {
	Warn(message string)
	Messages() []string
}

type buffer struct {
	messages []string
}

func NewRecorder() Recorder {
	return &buffer{}
}

func (l *buffer) Warn(message string) {
	l.messages = append(l.messages, message)
}

func (l *buffer) Messages() []string {
	return l.messages
}
