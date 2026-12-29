package log

import (
	"slices"

	"go.bytecodealliance.org/cm"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	hostlog "github.com/char2cs/crowbar/extensions/git/internal/host/log"
)

type Log struct {
	entries []Entry
	title   string
	facts   []Fact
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

func (l *Log) Facts(
	title string,
	facts []Fact,
) {
	l.title = title
	l.facts = slices.Clone(facts)
}

func (l *Log) FactsTitle() string {
	return l.title
}

func (l *Log) CurrentFacts() []Fact {
	return slices.Clone(l.facts)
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

func factOf(row witlog.Fact) Fact {
	note := ""
	if held := row.Note.Some(); held != nil {
		note = *held
	}
	return Fact{Label: row.Label, Value: row.Value, Tone: row.Tone.String(), Note: note}
}

func Table(sink *Log) hostlog.Imports {
	return hostlog.Imports{
		Write: func(
			level witlog.Level,
			msg string,
		) {
			sink.Write(levelOf(level), msg)
		},
		Facts: func(
			title string,
			rows cm.List[witlog.Fact],
		) {
			var mapped []Fact
			for _, row := range rows.Slice() {
				mapped = append(mapped, factOf(row))
			}
			sink.Facts(title, mapped)
		},
	}
}
