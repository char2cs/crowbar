package log

import "slices"

type Log struct {
	entries []Entry
	status  []StatusLine
}

func NewLog() *Log {
	return &Log{}
}

func (l *Log) Write(
	level Level,
	message string,
) {
	l.entries = append(l.entries, Entry{Level: level, Message: message})
}

func (l *Log) Status(lines []StatusLine) {
	l.status = slices.Clone(lines)
}

func (l *Log) Entries() []Entry {
	return slices.Clone(l.entries)
}

func (l *Log) CurrentStatus() []StatusLine {
	return slices.Clone(l.status)
}
