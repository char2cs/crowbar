package rig

type silentLogger struct {
	warnings []string
}

func (l *silentLogger) Warn(message string) {
	l.warnings = append(l.warnings, message)
}
