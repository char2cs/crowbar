package script

type Log struct {
	Debugged []string
	Warned   []string
}

func (l *Log) Debug(message string) {
	l.Debugged = append(l.Debugged, message)
}

func (l *Log) Warn(message string) {
	l.Warned = append(l.Warned, message)
}
