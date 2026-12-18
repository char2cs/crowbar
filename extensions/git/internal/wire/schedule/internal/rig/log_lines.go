package rig

type logLines struct {
	debug []string
	warn  []string
}

func (l *logLines) Debug(message string) {
	l.debug = append(l.debug, message)
}

func (l *logLines) Warn(message string) {
	l.warn = append(l.warn, message)
}
