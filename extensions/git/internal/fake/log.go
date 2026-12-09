package fake

import "slices"

type Log struct {
	entries []LogEntry
	status  []StatusLine
}

func NewLog() *Log {
	return &Log{}
}

func (l *Log) Write(
	level LogLevel,
	message string,
) {
	l.entries = append(l.entries, LogEntry{Level: level, Message: message})
}

func (l *Log) Status(lines []StatusLine) {
	l.status = slices.Clone(lines)
}

func (l *Log) Entries() []LogEntry {
	return slices.Clone(l.entries)
}

func (l *Log) CurrentStatus() []StatusLine {
	return slices.Clone(l.status)
}
