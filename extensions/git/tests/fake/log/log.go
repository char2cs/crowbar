package log

import (
	"slices"

	"go.bytecodealliance.org/cm"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	hostlog "github.com/char2cs/crowbar/extensions/git/internal/host/log"
)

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

func (l *Log) CurrentStatus() []StatusLine {
	return slices.Clone(l.status)
}

func (l *Log) Entries() []Entry {
	return slices.Clone(l.entries)
}

func levelOf(level witlog.Level) Level {
	switch level {
	case witlog.LevelDebug:
		return LevelDebug
	case witlog.LevelWarn:
		return LevelWarn
	case witlog.LevelError:
		return LevelError
	case witlog.LevelInfo:
		return LevelInfo
	}
	return LevelInfo
}

func Table(sink *Log) hostlog.Imports {
	return hostlog.Imports{
		Write: func(
			level witlog.Level,
			msg string,
		) {
			sink.Write(levelOf(level), msg)
		},
		Status: func(lines cm.List[cm.Tuple[witlog.Tone, string]]) {
			var mapped []StatusLine
			for _, line := range lines.Slice() {
				mapped = append(mapped, StatusLine{Tone: line.F0.String(), Text: line.F1})
			}
			sink.Status(mapped)
		},
	}
}
