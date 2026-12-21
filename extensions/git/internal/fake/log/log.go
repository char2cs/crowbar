package log

import (
	"slices"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	hostlog "github.com/char2cs/crowbar/extensions/git/internal/host/log"
)

type Log struct {
	entries []Entry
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

func (l *Log) Entries() []Entry {
	return slices.Clone(l.entries)
}

func tlogLevelOf(level witlog.Level) Level {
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
			sink.Write(tlogLevelOf(level), msg)
		},
	}
}
