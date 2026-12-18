package script

type Logger struct {
	Warnings []string
}

func (l *Logger) Warn(message string) {
	l.Warnings = append(l.Warnings, message)
}
